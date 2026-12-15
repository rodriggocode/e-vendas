package orders

import (
	"net/http"

	"e-vendas/internal/handler/orders/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	orderCase "e-vendas/internal/usecase/orders"
)

// CreateOrder: cliente logado fecha o pedido na loja. O customer sai do
// token (nunca da tela) e o backend recalcula preço/frete.
func (h *orderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	storeID := r.PathValue("store_id")
	if !isUUID(storeID) {
		responses.ResponseError(w, http.StatusBadRequest, "invalid_store_id", "store_id invalido")
		return
	}

	var req dto.CreateOrderRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	items := make([]orderCase.CreateItemInput, 0, len(req.Items))
	for _, it := range req.Items {
		extras := make([]orderCase.CreateExtraInput, 0, len(it.Extras))
		for _, ex := range it.Extras {
			extras = append(extras, orderCase.CreateExtraInput{ProductExtraID: ex.ProductExtraID, Quantity: ex.Quantity})
		}
		items = append(items, orderCase.CreateItemInput{
			ProductID: it.ProductID, Quantity: it.Quantity, Notes: it.Notes,
			Color: it.Color, Size: it.Size, FulfillmentType: it.FulfillmentType, Extras: extras,
		})
	}

	order, err := h.orderCase.CreateOrder(r.Context(), storeID, userID, orderCase.CreateInput{
		Items:           items,
		FulfillmentType: req.FulfillmentType,
		PaymentMethod:   req.PaymentMethod,
		ShippingAddress: req.ShippingAddress,
		ChangeForCents:  req.ChangeForCents,
		Notes:           req.Notes,
		CustomerName:    req.CustomerName,
		CustomerPhone:   req.CustomerPhone,
	})
	if err != nil {
		h.respondErr(w, r, "orders.create", userID, err)
		return
	}
	responses.JSON(w, http.StatusCreated, order)
}
