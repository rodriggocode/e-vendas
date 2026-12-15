package storeinvites

import (
	"net/http"

	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// ListStoreInvites e a listagem do admin (mais novos primeiro).
func (h *storeInviteHandler) ListStoreInvites(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	items, err := h.inviteCase.ListStoreInvites(r.Context(), adminID)
	if err != nil {
		shared.LogErroInterno(r.Context(), "store_invites.list", err, adminID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, items)
}
