package orders

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

const (
	maxReceiptBytes = 5 << 20
	maxReceiptBody  = maxReceiptBytes + (1 << 20) // multipart overhead
)

// receiptUploadResponse é a resposta do endpoint de upload de receipt.
type receiptUploadResponse struct {
	URL string `json:"url"`
}

var extPorTipoReceita = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// UploadReceipt godoc
// @Summary Upload de foto da receita médica para um pedido
// @Description Cliente envia a foto da receita associada a um pedido que contém item(s) com tem_receita=true.
// @Tags orders
// @Accept multipart/form-data
// @Produce json
// @Param order_id path string true "ID do pedido"
// @Param file formData file true "Arquivo da foto da receita (JPEG/PNG/WebP, até 5 MB)"
// @Success 201 {object} receiptUploadResponse {"url": "/uploads/{store_id}/{arquivo}"}
// @Failure 400 {object} receiptUploadError {"message": "..."}
// @Failure 401 {object} receiptUploadError {"message": "..."}
// @Failure 403 {object} receiptUploadError {"message": "..."}
// @Failure 404 {object} receiptUploadError {"message": "..."}
// @Failure 409 {object} receiptUploadError {"message": "..."}
// @Router /api/v1/me/orders/{order_id}/receipt [post]
func (h *orderHandler) UploadReceipt(w http.ResponseWriter, r *http.Request) {
	orderID := r.PathValue("order_id")

	if !isUUID(orderID) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_order_id", "order_id invalido")
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	// Buscar o pedido garantindo que pertence ao usuario autenticado
	order, err := h.repo.GetOrderByUser(r.Context(), userID, orderID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "pedido nao encontrado")
		} else {
			shared.LogErroInterno(r.Context(), "orders.upload_receipt.get_order_err", err, userID)
			responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		}
		return
	}

	// Verificar status (não permitir delivered ou cancelled)
	switch order.Status {
	case "delivered", "cancelled":
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", "nao e permitido enviar receita para pedidos "+order.Status)
		return
	}

	// Verificar se já tem receipt (máximo uma por pedido)
	if order.ReceiptURL != "" {
		responses.ResponseError(w, http.StatusConflict, "conflict", "receita ja enviada para este pedido (máximo uma por pedido)")
		return
	}

	// Verificar se tem item com tem_receita=true
	hasReceiptItem, err := h.repo.CheckOrderHasReceiptItem(r.Context(), orderID, order.StoreID)
	if err != nil {
		shared.LogErroInterno(r.Context(), "orders.upload_receipt.check_item_err", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	if !hasReceiptItem {
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", "este pedido nao contém produtos que exigem receita (tem_receita=true)")
		return
	}

	// Limita o corpo ANTES do parse: ParseMultipartForm so controla a
	// memoria, nao o tamanho total gravado em disco.
	r.Body = http.MaxBytesReader(w, r.Body, maxReceiptBody)
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", "formulario invalido ou arquivo maior que 5 MB")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", "campo 'file' é obrigatório")
		return
	}
	defer file.Close()

	receiptURL, err := h.saveReceiptImage(r, file, userID, order.StoreID)
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusBadRequest, "bad_request", vErr.Message)
			return
		}
		shared.LogErroInterno(r.Context(), "orders.upload_receipt.save", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	// Persistir receipt_url no pedido
	if err := h.repo.UpdateOrderReceipt(r.Context(), orderID, receiptURL); err != nil {
		shared.LogErroInterno(r.Context(), "orders.upload_receipt.update_err", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusCreated, receiptUploadResponse{URL: receiptURL})
}

// saveReceiptImage valida o CONTEUDO (magic bytes) e grava com nome
// aleatorio em {uploadDir}/{store_id}/{hex}.{ext}. Nada do filename ou
// Content-Type enviado pelo cliente e usado para compor o caminho.
func (h *orderHandler) saveReceiptImage(r *http.Request, src io.Reader, userID int, storeID string) (string, error) {
	content, err := io.ReadAll(io.LimitReader(src, maxReceiptBytes+1))
	if err != nil {
		return "", fmt.Errorf("lendo arquivo de receita: %w", err)
	}
	if len(content) == 0 {
		return "", &domain.ValidationError{Message: "arquivo de receita vazio"}
	}
	if len(content) > maxReceiptBytes {
		return "", &domain.ValidationError{Message: "arquivo excede o limite de 5 MB"}
	}

	ext, ok := extPorTipoReceita[http.DetectContentType(content)]
	if !ok {
		return "", &domain.ValidationError{Message: "tipo de arquivo inválido, use JPEG, PNG ou WebP"}
	}

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("gerando nome do arquivo: %w", err)
	}
	filename := hex.EncodeToString(raw) + ext

	dir := filepath.Join(h.uploadDir, storeID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("criando diretorio de upload: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, filename), content, 0o644); err != nil {
		return "", fmt.Errorf("gravando receita: %w", err)
	}

	slog.InfoContext(r.Context(), "auditoria: receita medica enviada",
		"op", "orders.upload_receipt", "user_id", userID, "store_id", storeID, "arquivo", filename)
	return "/uploads/" + storeID + "/" + filename, nil
}
