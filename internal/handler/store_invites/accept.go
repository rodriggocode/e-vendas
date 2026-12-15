package storeinvites

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/handler/store_invites/dto"
	"e-vendas/internal/responses"
	inviteCase "e-vendas/internal/usecase/store_invites"
)

// AcceptStoreInvite e o aceite publico pelo link do convite (sem
// login): cria a conta do lojista e a loja pending dele de uma vez.
// O token vem na URL; aqui so o hash dele e comparado no banco.
func (h *storeInviteHandler) AcceptStoreInvite(w http.ResponseWriter, r *http.Request) {
	var req dto.AcceptStoreInviteRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	invite, err := h.inviteCase.AcceptStoreInvite(r.Context(), r.PathValue("token"), inviteCase.AcceptInput{
		UserName:         req.UserName,
		UserEmail:        req.UserEmail,
		UserPhone:        req.UserPhone,
		Password:         req.Password,
		StoreName:        req.StoreName,
		StoreDescription: req.StoreDescription,
		StoreWhatsApp:    req.StoreWhatsApp,
		StoreCity:        req.StoreCity,
	})
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "email ja cadastrado")
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "convite nao encontrado")
			return
		}
		shared.LogErroInterno(r.Context(), "store_invites.accept", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusCreated, invite)
}
