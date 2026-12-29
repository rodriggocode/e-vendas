package addresses

import (
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"net/http"
)

func (h *addressHandler) DeleteAddress(w http.ResponseWriter, r *http.Request) {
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

	if err := h.addressCase.DeleteAddress(r.Context(), customerID, addressID); err != nil {
		h.respondErr(w, r, "addresses.delete", userID, err)
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}
