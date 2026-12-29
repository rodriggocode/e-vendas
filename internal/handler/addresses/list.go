package addresses

import (
	"e-vendas/internal/handler/addresses/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"net/http"
)

func (h *addressHandler) ListAddresses(w http.ResponseWriter, r *http.Request) {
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

	items, err := h.addressCase.ListAddresses(r.Context(), customerID)
	if err != nil {
		h.respondErr(w, r, "address.list", userID, err)
		return
	}

	responses.JSON(w, http.StatusOK, dto.ListAddressesResponse{Items: items})
}
