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

type categoryHandler struct {
	categoryCase *categoryCase.CategoryUseCase
}

func NewCategoryHandler(categoryCase *categoryCase.CategoryUseCase) categoryHandler {
	return categoryHandler{categoryCase: categoryCase}
}

func (h *categoryHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	var req dto.CreateCategoryRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	category, err := h.categoryCase.CreateCategory(r.Context(), categoryCase.CreateInput{
		Name: req.Name, ParentCategoryID: req.ParentCategoryID, SortOrder: req.SortOrder,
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
		shared.LogErroInterno(r.Context(), "categories.create", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusCreated, category)
}
