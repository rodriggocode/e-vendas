package product_extras

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

func (h *productExtraHandler) ListProductExtras(w http.ResponseWriter, r *http.Request) {

	ownerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID, ok := middleware.StoreIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	// onlyActive=false: o lojista gerencia ativos e desativados.
	items, err := h.productExtraCase.ListProductExtras(r.Context(), storeID, r.PathValue("product_id"), false)
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}

		shared.LogErroInterno(r.Context(), "product_extras.list", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, items)
}
