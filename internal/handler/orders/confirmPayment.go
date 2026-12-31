package orders

import (
	"net/http"

	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// ConfirmPixPayment: lojista confirma, manualmente, que o Pix estático
// entrou na conta. Isso muda somente payment_status/payment audit;
// o status logístico continua sendo avançado pelo endpoint de status.
func (h *orderHandler) ConfirmPixPayment(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	storeID := r.PathValue("store_id")
	orderID := r.PathValue("order_id")
	if !isUUID(storeID) || !isUUID(orderID) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_order_id", "pedido invalido")
		return
	}

	order, err := h.orderCase.ConfirmPixPayment(r.Context(), storeID, orderID, userID)
	if err != nil {
		h.respondErr(w, r, "orders.confirm_pix_payment", userID, err)
		return
	}
	responses.JSON(w, http.StatusOK, order)
}
