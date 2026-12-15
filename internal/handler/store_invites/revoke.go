package storeinvites

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// RevokeStoreInvite revoga um convite pendente (DELETE no roteamento,
// sem apagar a linha: o historico fica com status=revoked).
func (h *storeInviteHandler) RevokeStoreInvite(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	err := h.inviteCase.RevokeStoreInvite(r.Context(), adminID, r.PathValue("invite_id"))
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "convite nao encontrado")
			return
		}
		if errors.Is(err, domain.ErrForbidden) {
			responses.ResponseError(w, http.StatusForbidden, "forbidden", "acesso negado")
			return
		}
		shared.LogErroInterno(r.Context(), "store_invites.revoke", err, adminID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}
