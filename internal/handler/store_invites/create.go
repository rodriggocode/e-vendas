package storeinvites

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/handler/store_invites/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	inviteCase "e-vendas/internal/usecase/store_invites"
)

type storeInviteHandler struct {
	inviteCase *inviteCase.StoreInviteUseCase
}

func NewStoreInviteHandler(inviteCase *inviteCase.StoreInviteUseCase) storeInviteHandler {
	return storeInviteHandler{inviteCase: inviteCase}
}

func (h *storeInviteHandler) CreateStoreInvite(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	var req dto.CreateStoreInviteRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	created, err := h.inviteCase.CreateStoreInvite(r.Context(), adminID, inviteCase.CreateInput{
		Name: req.Name, Email: req.Email, Phone: req.Phone, ExpiresInDays: req.ExpiresInDays,
	})
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "convite ja existe")
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "admin nao encontrado")
			return
		}
		shared.LogErroInterno(r.Context(), "store_invites.create", err, adminID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	// O token puro volta so aqui (201); depois disso so o hash fica
	// no banco e a lista nunca expoe nem um nem outro.
	responses.JSON(w, http.StatusCreated, created)
}
