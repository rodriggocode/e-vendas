package addresses

import (
	"e-vendas/internal/handler/addresses/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	addressCase "e-vendas/internal/usecase/addresses"
	"net/http"
)

func (h *addressHandler) UpdateAddress(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	customerID := r.PathValue("customer_id")
	addressID := r.PathValue("address_id")

	if customerID == "" || addressID == "" {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_id", "id invalido")
		return
	}
	if !h.autorizarCliente(w, r, customerID, userID) {
		return
	}

	var req dto.UpdateAddressRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	addr, err := h.addressCase.UpdateAddress(r.Context(), addressCase.UpdateInput{
		CustomerID:    customerID,
		AddressID:     addressID,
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
		h.respondErr(w, r, "addresses.update", userID, err)
		return
	}

	responses.JSON(w, http.StatusOK, addr)
}
