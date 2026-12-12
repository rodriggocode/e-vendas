package categories

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/categories/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	categoryCase "e-vendas/internal/usecase/categories"
)

func (h *categoryHandler) UpdateCategory(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	var req dto.UpdateCategoryRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	category, err := h.categoryCase.UpdateCategory(r.Context(), r.PathValue("id"), categoryCase.UpdateInput{
		Name: req.Name, ParentCategoryID: req.ParentCategoryID, SortOrder: req.SortOrder, Active: req.Active,
	})
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "categoria ja cadastrada")
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "categoria nao encontrada")
			return
		}
		shared.LogErroInterno(r.Context(), "categories.update", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusOK, category)
}
