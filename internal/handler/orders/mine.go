package orders

import (
	"net/http"

	"e-vendas/internal/handler/orders/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// ListMyOrders é o histórico de compras do cliente logado (todas as lojas).
func (h *orderHandler) ListMyOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	page := atoiOuPadrao(r.URL.Query().Get("page"), 1)
	perPage := atoiOuPadrao(r.URL.Query().Get("per_page"), 20)
	// ?ativo=true (ou ?active=true): so pedidos em andamento.
	active := r.URL.Query().Get("ativo") == "true" || r.URL.Query().Get("active") == "true"

	items, total, page, perPage, err := h.orderCase.ListMyOrders(r.Context(), userID, page, perPage, active)
	if err != nil {
		h.respondErr(w, r, "orders.list_mine", userID, err)
		return
	}
	responses.JSON(w, http.StatusOK, dto.ListOrdersResponse{
		Items: items, Page: page, PerPage: perPage, Total: total,
	})
}

// GetMyOrder é o acompanhamento de UM pedido: detalhe + timeline de
// status, só do dono. Diferente do histórico: aqui o cliente vê onde o
// pedido está agora.
func (h *orderHandler) GetMyOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	orderID := r.PathValue("order_id")
	if !isUUID(orderID) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_order_id", "order_id invalido")
		return
	}
	order, err := h.orderCase.GetMyOrder(r.Context(), userID, orderID)
	if err != nil {
		h.respondErr(w, r, "orders.get_mine", userID, err)
		return
	}
	responses.JSON(w, http.StatusOK, order)
}
