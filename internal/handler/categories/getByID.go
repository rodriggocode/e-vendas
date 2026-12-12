package categories

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

func (h *categoryHandler) GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	category, err := h.categoryCase.GetCategoryByID(r.Context(), r.PathValue("id"))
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
		shared.LogErroInterno(r.Context(), "categories.get_by_id", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusOK, category)
}
