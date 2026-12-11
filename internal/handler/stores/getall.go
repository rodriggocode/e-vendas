package stores

import (
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"net/http"
)

func (h *storeHandler) ListByUser(w http.ResponseWriter, r *http.Request) {

	ownerID, ok := middleware.UserIDFromContext(r.Context())

	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	list, err := h.storeCase.ListByUser(r.Context(), ownerID)
	if err != nil {
		shared.LogErroInterno(r.Context(), "stores.list_by_user", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, list)
}
