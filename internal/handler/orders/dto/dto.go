package dto

import (
	"encoding/json"

	"e-vendas/internal/domain/orders"
)

type CreateExtraRequest struct {
	ProductExtraID string `json:"product_extra_id"`
	Quantity       int    `json:"quantity"`
}

type CreateItemRequest struct {
	ProductID string               `json:"product_id"`
	Quantity  int                  `json:"quantity"`
	Notes     string               `json:"notes"`
	Color     string               `json:"color"`
	Size      string               `json:"size"`
	// FulfillmentType e por item; vazio usa o do pedido (legado).
	FulfillmentType string             `json:"fulfillment_type"`
	Extras          []CreateExtraRequest `json:"extras"`
}

// CreateOrderRequest é o carrinho confirmado: só ids e quantidades —
// preço/frete são recalculados no backend (nunca vêm da tela).
type CreateOrderRequest struct {
	Items           []CreateItemRequest `json:"items"`
	FulfillmentType string              `json:"fulfillment_type"`
	PaymentMethod   string              `json:"payment_method"`
	ShippingAddress json.RawMessage     `json:"shipping_address"`
	ChangeForCents  *int64              `json:"change_for_cents"`
	Notes           string              `json:"notes"`
	CustomerName    string              `json:"customer_name"`
	CustomerPhone   string              `json:"customer_phone"`
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

type ListOrdersResponse struct {
	Items   []orders.Order `json:"items"`
	Page    int            `json:"page"`
	PerPage int            `json:"per_page"`
	Total   int            `json:"total"`
}
