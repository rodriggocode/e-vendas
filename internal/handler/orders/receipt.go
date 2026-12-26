package orders

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"e-vendas/internal/domain"
	"e-vendas/internal/responses"
	"e-vendas/internal/middleware"
)

// receiptUploadResponse é a resposta do endpoint de upload de receipt.
type receiptUploadResponse struct {
	URL string `json:"url"`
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

	// Buscar o pedido
	order, err := h.repo.GetMyOrder(r.Context(), orderID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "pedido nao encontrado")
		} else {
			responses.ResponseError(w, http.StatusInternalServerError, "orders.upload_receipt.get_order_err", err.Error())
		}
		return
	}

	// Verificar se pertence ao usuário
	if order.CustomerID != fmt.Sprintf("%d", userID) {
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "voce nao tem acesso a este pedido")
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
		responses.ResponseError(w, http.StatusInternalServerError, "orders.upload_receipt.check_item_err", err.Error())
		return
	}
	if !hasReceiptItem {
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", "este pedido nao contém produtos que exigem receita (tem_receita=true)")
		return
	}

	// Parse multipart form
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", "erro ao parsear formulário: "+err.Error())
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", "campo 'file' é obrigatório")
		return
	}
	defer file.Close()

	// Upload do arquivo
	receiptURL, err := uploadFile(handler, order.StoreID)
	if err != nil {
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}

	// Persistir receipt_url no pedido
	err = h.repo.UpdateOrderReceipt(r.Context(), orderID, receiptURL)
	if err != nil {
		responses.ResponseError(w, http.StatusInternalServerError, "orders.upload_receipt.update_err", err.Error())
		return
	}

	responses.JSON(w, http.StatusCreated, receiptUploadResponse{URL: receiptURL})
}

// uploadFile faz o upload do arquivo e retorna a URL relativa.
func uploadFile(file *multipart.FileHeader, storeID string) (string, error) {
	fileHeader := file.Header.Get("Content-Type")
	if fileHeader == "" {
		return "", &domain.ValidationError{Message: "tipo de arquivo não informado"}
	}

	// Aceitar apenas JPEG, PNG e WebP
	switch {
	case strings.Contains(fileHeader, "image/jpeg"):
	case strings.Contains(fileHeader, "image/png"):
	case strings.Contains(fileHeader, "image/webp"):
	default:
		return "", &domain.ValidationError{Message: "tipo de arquivo inválido, use JPEG, PNG ou WebP"}
	}

	// Validar tamanho (5 MB limite) e salvar
	src, err := file.Open()
	if err != nil {
		return "", &domain.ValidationError{Message: "erro ao abrir arquivo"}
	}
	defer src.Close()

	// Gerar nome único
	ext := filepath.Ext(file.Filename)
	if ext == "" {
		ext = ".jpg"
	}
	ext = strings.ToLower(ext)
	if ext != ".jpg" && ext != ".png" && ext != ".webp" {
		ext = ".jpg"
	}

	uniqueID := strings.ReplaceAll(file.Filename, ext, "")
	if len(uniqueID) > 32 {
		uniqueID = uniqueID[:32]
	}

	destDir := filepath.Join("uploads", storeID)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", &domain.ValidationError{Message: "erro ao criar diretório de upload"}
	}

	destFileName := uniqueID + ext
	destPath := filepath.Join(destDir, destFileName)

	// Salvar arquivo
	out, err := os.Create(destPath)
	if err != nil {
		return "", &domain.ValidationError{Message: "erro ao salvar arquivo"}
	}
	defer out.Close()

	// Copiar conteúdo e validar limite 5 MB
	n, err := out.ReadFrom(src)
	if err != nil {
		return "", &domain.ValidationError{Message: "erro ao gravar arquivo"}
	}
	if n >= 5*1024*1024 {
		out.Close()
		os.Remove(destPath)
		return "", &domain.ValidationError{Message: "arquivo excede o limite de 5 MB"}
	}

	return "/uploads/" + storeID + "/" + destFileName, nil
}
