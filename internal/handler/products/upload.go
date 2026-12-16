package products

import (
	"errors"
	"io"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	productCase "e-vendas/internal/usecase/products"
)

type uploadImageResponse struct {
	URL string `json:"url"`
}

// UploadProductImage recebe a foto do produto do lojista
// (POST /stores/{store_id}/products/images, multipart campo "file")
// e devolve 201 {"url":"/uploads/{store_id}/{arquivo}"} — URL curta e
// relativa para entrar em images[] na criacao/edicao do produto.
// So o dono, com RequireStoreMember na rota; o teto de tamanho e
// aplicado aqui (413) e no usecase (5 MB apos ler o conteudo).
func (h *productHandler) UploadProductImage(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID, ok := middleware.StoreIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	role, _ := middleware.StoreRoleFromContext(r.Context())
	if role != stores.StoreRoleOwner {
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode enviar foto de produto")
		return
	}

	// Teto do corpo = imagem (5 MB) + overhead do multipart.
	r.Body = http.MaxBytesReader(w, r.Body, productCase.MaxProductImageBytes+(1<<20))
	if err := r.ParseMultipartForm(productCase.MaxProductImageBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			responses.ResponseError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "imagem maior que 5 MB")
			return
		}
		responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", "envie a foto como multipart/form-data no campo file")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", "campo file obrigatorio")
		return
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, productCase.MaxProductImageBytes+1))
	if err != nil {
		shared.LogErroInterno(r.Context(), "products.upload_image.read", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	url, err := h.productCase.SaveProductImage(r.Context(), userID, storeID, content)
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		shared.LogErroInterno(r.Context(), "products.upload_image", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusCreated, uploadImageResponse{URL: url})
}
