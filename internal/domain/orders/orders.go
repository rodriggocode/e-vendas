package orders

import (
	"encoding/json"
	"time"
)

// Pedido espelha a tabela orders (migration 000010), com os snapshots de
// itens/adicionais (000011/000020), o histórico de status (000012) e a
// fila de avisos ao cliente (000021).
type Order struct {
	ID              string          `json:"id"`
	StoreID         string          `json:"store_id"`
	StoreName       string          `json:"store_name,omitempty"`
	StoreSlug       string          `json:"store_slug,omitempty"`
	CustomerID      string          `json:"customer_id"`
	Number          int64           `json:"number"`
	TrackingCode    string          `json:"tracking_code"`
	Status          string          `json:"status"`
	FulfillmentType string          `json:"fulfillment_type"`
	PaymentMethod   string          `json:"payment_method"`
	PaymentStatus   string          `json:"payment_status"`
	PaidAt          *time.Time      `json:"paid_at"`
	SubtotalCents   int64           `json:"subtotal_cents"`
	DiscountCents   int64           `json:"discount_cents"`
	ShippingCents   int64           `json:"shipping_cents"`
	TotalCents      int64           `json:"total_cents"`
	Notes           string          `json:"notes"`
	ShippingAddress json.RawMessage `json:"shipping_address"`
	ChangeForCents  *int64          `json:"change_for_cents"`
	// TrocoCents e calculado no servidor (pagarCom - total) quando o
	// pagamento e dinheiro com troco; nunca vem da tela.
	TrocoCents       *int64     `json:"troco_cents,omitempty"`
	ReceiptURL       string     `json:"receipt_url,omitempty"`
	CancelReason     string     `json:"cancel_reason"`
	ConfirmedAt      *time.Time `json:"confirmed_at"`
	PreparingAt      *time.Time `json:"preparing_at"`
	ReadyAt          *time.Time `json:"ready_at"`
	OutForDeliveryAt *time.Time `json:"out_for_delivery_at"`
	DeliveredAt      *time.Time `json:"delivered_at"`
	CancelledAt      *time.Time `json:"cancelled_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`

	// Itens e histórico só vêm nas consultas de detalhe (acompanhamento).
	Items   []OrderItem          `json:"items,omitempty"`
	History []OrderStatusHistory `json:"history,omitempty"`

	// CustomerName/CustomerPhone vêm do cadastro do cliente (JOIN customers)
	// nas consultas; na criação são o snapshot do request ou da conta logada.
	CustomerName  string `json:"customer_name,omitempty"`
	CustomerPhone string `json:"customer_phone,omitempty"`
}

// OrderItem espelha order_items: nome e preço são snapshot da compra,
// assim como cor/tamanho escolhidos (cadastro do lojista na época) e a
// forma de recebimento DESTE item (entrega ou retirada, 000024).
type OrderItem struct {
	ID              string           `json:"id"`
	OrderID         string           `json:"order_id"`
	ProductID       string           `json:"product_id"`
	StoreID         string           `json:"store_id"`
	ProductName     string           `json:"product_name"`
	Quantity        int              `json:"quantity"`
	Notes           string           `json:"notes"`
	UnitPriceCents  int64            `json:"unit_price_cents"`
	Color           string           `json:"color,omitempty"`
	Size            string           `json:"size,omitempty"`
	FulfillmentType string           `json:"fulfillment_type"`
	Extras          []OrderItemExtra `json:"extras,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
}

// OrderItemExtra espelha order_item_extras (migration 000020): adicional
// escolhido, com nome/preço da época da compra.
type OrderItemExtra struct {
	ID             string    `json:"id"`
	OrderID        string    `json:"order_id"`
	OrderItemID    string    `json:"order_item_id"`
	StoreID        string    `json:"store_id"`
	ProductID      string    `json:"product_id"`
	ProductExtraID string    `json:"product_extra_id"`
	Name           string    `json:"name"`
	UnitPriceCents int64     `json:"unit_price_cents"`
	Quantity       int       `json:"quantity"`
	CreatedAt      time.Time `json:"created_at"`
}

// OrderStatusHistory espelha order_status_history (migration 000012):
// a timeline que o cliente vê no acompanhamento do pedido.
type OrderStatusHistory struct {
	ID              string    `json:"id"`
	OrderID         string    `json:"order_id"`
	StoreID         string    `json:"store_id"`
	FromStatus      *string   `json:"from_status"`
	ToStatus        string    `json:"to_status"`
	ChangedByUserID *int      `json:"changed_by_user_id"`
	Note            string    `json:"note"`
	CreatedAt       time.Time `json:"created_at"`
}

// PendingEmail é uma linha da fila order_notifications (canal e-mail)
// já com o contexto do pedido, pronta para o worker enviar.
type PendingEmail struct {
	NotificationID string
	OrderID        string
	OrderNumber    int64
	TrackingCode   string
	StoreName      string
	Destination    string
	Event          string
	ToStatus       string
}

// Situações financeiras do pedido (orders.payment_status, migration 000025).
// A confirmação do Pix estático é manual: o pedido nasce pendente e só
// vira pago quando o lojista confirma o recebimento.
const (
	PaymentStatusPending   = "pending"
	PaymentStatusPaid      = "paid"
	PaymentStatusRejected  = "rejected"
	PaymentStatusExpired   = "expired"
	PaymentStatusRefunded  = "refunded"
	PaymentStatusCancelled = "cancelled"
)

// Status possíveis do pedido (CHECK da migration 000010).
const (
	StatusPending        = "pending"
	StatusConfirmed      = "confirmed"
	StatusPreparing      = "preparing"
	StatusReady          = "ready"
	StatusOutForDelivery = "out_for_delivery"
	StatusDelivered      = "delivered"
	StatusCancelled      = "cancelled"
)

// NotificationEvent é o espelho do CHECK de order_notifications.event.
const (
	EventReceived       = "received"
	EventConfirmed      = "confirmed"
	EventPreparing      = "preparing"
	EventReady          = "ready"
	EventOutForDelivery = "out_for_delivery"
	EventDelivered      = "delivered"
	EventCancelled      = "cancelled"
)

// CanTransition diz se a loja pode mover o pedido de -> para, conforme o
// fulfillment (retirada não sai para entrega).
func CanTransition(from, to, fulfillment string) bool {
	switch from {
	case StatusPending:
		return to == StatusConfirmed || to == StatusCancelled
	case StatusConfirmed:
		return to == StatusPreparing || to == StatusCancelled
	case StatusPreparing:
		return to == StatusReady || to == StatusCancelled
	case StatusReady:
		if to == StatusCancelled || to == StatusDelivered {
			return true
		}
		return to == StatusOutForDelivery && fulfillment == "delivery"
	case StatusOutForDelivery:
		return to == StatusDelivered
	default:
		return false
	}
}

// NotifyOn diz se a mudança para esse status gera aviso ao cliente.
// "preparing"/"ready" ficam só no histórico, sem mensagem (anti-spam).
func NotifyOn(toStatus string) bool {
	switch toStatus {
	case StatusPending, StatusConfirmed, StatusOutForDelivery, StatusDelivered, StatusCancelled:
		return true
	default:
		return false
	}
}
