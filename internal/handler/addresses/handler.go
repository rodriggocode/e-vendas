package addresses

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
	addressCase "e-vendas/internal/usecase/addresses"
)

type addressHandler struct {
	addressCase *addressCase.AddressUseCase
}

func NewAddressHandler(addressCase *addressCase.AddressUseCase) addressHandler {
	return addressHandler{addressCase: addressCase}
}

func (h *addressHandler) respondErr(w http.ResponseWriter, r *http.Request, op string, userID int, err error) {
	var vErr *domain.ValidationError
	if errors.As(err, &vErr) {
		responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		responses.ResponseError(w, http.StatusNotFound, "not_found", "nao encontrado")
		return
	}
	if errors.Is(err, domain.ErrConflict) {
		responses.ResponseError(w, http.StatusConflict, "conflict", "conflito")
		return
	}
	shared.LogErroInterno(r.Context(), op, err, userID)
	responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
}
