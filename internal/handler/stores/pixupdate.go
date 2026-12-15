package stores

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/handler/stores/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	storeusecase "e-vendas/internal/usecase/stores"
)

// UpdateStorePix e o endpoint dedicado dos dados de pagamento da loja
// (PUT /stores/{store_id}/pix): so o dono, com validacao propria de
// tipo+chave Pix no usecase e auditoria da mudanca.
func (h *storeHandler) UpdateStorePix(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID, ok := middleware.StoreIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	role, _ := middleware.StoreRoleFromContext(r.Context())
	if role != stores.StoreRoleOwner {
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode editar os dados de pagamento")
		return
	}

	var req dto.PixUpdateRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	store, err := h.storeCase.UpdateStorePix(r.Context(), userID, storeID, storeusecase.PixUpdateInput{
		PixKey:              req.PixKey,
		PixKeyType:          req.PixKeyType,
		PaymentInstructions: req.PaymentInstructions,
	})
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "loja nao encontrada")
			return
		}
		if errors.Is(err, domain.ErrForbidden) {
			responses.ResponseError(w, http.StatusForbidden, "forbidden", "acesso negado")
			return
		}
		shared.LogErroInterno(r.Context(), "stores.pix_update", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, store)
}
