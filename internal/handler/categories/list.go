package categories

import (
	"net/http"

	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// ListCategories e a listagem do admin (todas, ativas e inativas).
func (h *categoryHandler) ListCategories(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	items, err := h.categoryCase.ListCategories(r.Context())
	if err != nil {
		shared.LogErroInterno(r.Context(), "categories.list", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusOK, items)
}

// ListActiveCategories e a listagem publica (sem auth, so ativas).
func (h *categoryHandler) ListActiveCategories(w http.ResponseWriter, r *http.Request) {
	items, err := h.categoryCase.ListActiveCategories(r.Context())
	if err != nil {
		shared.LogErroInterno(r.Context(), "categories.list_active", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusOK, items)
}
