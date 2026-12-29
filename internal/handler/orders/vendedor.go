package orders

import (
	"net/http"
	"strconv"

	"e-vendas/internal/handler/orders/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// ListVendedorPedidos é o histórico de pedidos de um vendedor
// (user_id) na loja, com itens e timeline. Usado pelo fluxo de caixa
// por funcionário/vendedor (o pedido grava user_id = criador).
//
// Autorização: o dono (owner) consulta qualquer vendedor da loja;
// funcionário (staff/seller) consulta APENAS o próprio caixa.
func (h *orderHandler) ListVendedorPedidos(w http.ResponseWriter, r *http.Request) {
	storeID, ok := middleware.StoreIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	actorID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	role, _ := middleware.StoreRoleFromContext(r.Context())

	userIDStr := r.PathValue("user_id")
	sellerID, err := strconv.Atoi(userIDStr)
	if err != nil || sellerID <= 0 {
		responses.ResponseError(w, http.StatusBadRequest, "validation_error", "user_id invalido")
		return
	}

	if role != "owner" && actorID != sellerID {
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "acesso negado")
		return
	}

	// Não enumera user_id de contas externas à loja.
	sellerRole, exists, err := h.sellerChecker.Membership(r.Context(), sellerID, storeID)
	if err != nil {
		shared.LogErroInterno(r.Context(), "orders.list_by_seller.membership", err, actorID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	if !exists || sellerRole == "" {
		responses.ResponseError(w, http.StatusNotFound, "not_found", "vendedor nao encontrado")
		return
	}

	items, err := h.orderCase.ListOrdersBySeller(r.Context(), storeID, sellerID)
	if err != nil {
		h.respondErr(w, r, "orders.list_by_seller", sellerID, err)
		return
	}
	responses.JSON(w, http.StatusOK, dto.ListOrdersResponse{
		Items:   items,
		Page:    1,
		PerPage: len(items),
		Total:   len(items),
	})
}
