package addresses

import (
	"net/http"

	"e-vendas/internal/handler/addresses/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	addressCase "e-vendas/internal/usecase/addresses"
)

func (h *addressHandler) CreateAddress(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	customerID := r.PathValue("customer_id")
	if customerID == "" {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_customer_id", "customer_id invalido")
		return
	}
	if !h.autorizarCliente(w, r, customerID, userID) {
		return
	}

	var req dto.CreateAddressRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	addr, err := h.addressCase.CreateAddress(r.Context(), addressCase.CreateInput{
		CustomerID:    customerID,
		Label:         req.Label,
		RecipientName: req.RecipientName,
		AddressLine:   req.AddressLine,
		Number:        req.Number,
		Complement:    req.Complement,
		Neighborhood:  req.Neighborhood,
		City:          req.City,
		State:         req.State,
		PostalCode:    req.PostalCode,
		IsDefault:     req.IsDefault,
	})
	if err != nil {
		h.respondErr(w, r, "addresses.create", userID, err)
		return
	}

	responses.JSON(w, http.StatusCreated, addr)
}
