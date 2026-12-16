package categories

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/categories"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// DeleteCategory (DELETE /api/v1/admin/categories/{id}): so admin da
// plataforma (RequireAdmin na rota). Com produtos ou subcategorias,
// responde 409 com o motivo — o front exibe a mensagem.
func (h *categoryHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	err := h.categoryCase.DeleteCategory(r.Context(), r.PathValue("id"))
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "categoria nao encontrada")
			return
		}
		if errors.Is(err, categories.ErrCategoryHasProducts) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "categoria possui produtos e nao pode ser apagada; mova os produtos para outra categoria ou desative esta")
			return
		}
		if errors.Is(err, categories.ErrCategoryHasSubcategories) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "categoria possui subcategorias e nao pode ser apagada; mova ou apague as subcategorias antes")
			return
		}
		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "categoria nao pode ser apagada agora; tente novamente")
			return
		}
		shared.LogErroInterno(r.Context(), "categories.delete", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusNoContent, nil)
}
