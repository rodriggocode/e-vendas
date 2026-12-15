package orders

import (
	"net/http"

	"e-vendas/internal/handler/orders/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// ListStoreOrders é o painel do lojista (membro da loja, via middleware).
func (h *orderHandler) ListStoreOrders(w http.ResponseWriter, r *http.Request) {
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
	page := atoiOuPadrao(r.URL.Query().Get("page"), 1)
	perPage := atoiOuPadrao(r.URL.Query().Get("per_page"), 20)
	status := r.URL.Query().Get("status")

	items, total, page, perPage, err := h.orderCase.ListStoreOrders(r.Context(), storeID, status, page, perPage)
	if err != nil {
		h.respondErr(w, r, "orders.list_store", userID, err)
		return
	}
	responses.JSON(w, http.StatusOK, dto.ListOrdersResponse{
		Items: items, Page: page, PerPage: perPage, Total: total,
	})
}

// GetStoreOrder é o detalhe do pedido no painel do lojista.
func (h *orderHandler) GetStoreOrder(w http.ResponseWriter, r *http.Request) {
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
	orderID := r.PathValue("order_id")
	if !isUUID(orderID) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_order_id", "order_id invalido")
		return
	}
	order, err := h.orderCase.GetStoreOrder(r.Context(), storeID, orderID)
	if err != nil {
		h.respondErr(w, r, "orders.get_store", userID, err)
		return
	}
	responses.JSON(w, http.StatusOK, order)
}

// UpdateOrderStatus avança o pedido no painel: grava histórico e
// enfileira o aviso ao cliente na mesma transação.
func (h *orderHandler) UpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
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
	orderID := r.PathValue("order_id")
	if !isUUID(orderID) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_order_id", "order_id invalido")
		return
	}

	var req dto.UpdateStatusRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}
	order, err := h.orderCase.UpdateStatus(r.Context(), storeID, orderID, userID, req.Status, req.Note)
	if err != nil {
		h.respondErr(w, r, "orders.update_status", userID, err)
		return
	}
	responses.JSON(w, http.StatusOK, order)
}
