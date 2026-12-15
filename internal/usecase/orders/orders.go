package orders

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/orders"
)

type OrderUseCase struct {
	repo orders.Repository
}

func NewOrderUseCase(repo orders.Repository) *OrderUseCase {
	return &OrderUseCase{repo: repo}
}

// CreateItemInput é um item do pedido como a tela manda (id do produto,
// quantidade e adicionais escolhidos; preço só é aceito do banco).
// Color/Size são a escolha entre as variações cadastradas pelo lojista
// (validadas no repositório); FulfillmentType é por item — vazio usa o
// fulfillment do pedido inteiro (compatibilidade).
type CreateItemInput struct {
	ProductID       string
	Quantity        int
	Notes           string
	Color           string
	Size            string
	FulfillmentType string
	Extras          []CreateExtraInput
}

type CreateExtraInput struct {
	ProductExtraID string
	Quantity       int
}

type CreateInput struct {
	Items           []CreateItemInput
	FulfillmentType string
	PaymentMethod   string
	ShippingAddress json.RawMessage
	ChangeForCents  *int64
	Notes           string
	// Snapshot opcional do cadastro informado no checkout; vazio usa o
	// nome/telefone da conta logada.
	CustomerName  string
	CustomerPhone string
}

func newTrackingCode() (string, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "EV" + hex.EncodeToString(b), nil
}

func normalizePage(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	return page, perPage
}

var validStatuses = map[string]bool{
	orders.StatusPending:        true,
	orders.StatusConfirmed:      true,
	orders.StatusPreparing:      true,
	orders.StatusReady:          true,
	orders.StatusOutForDelivery: true,
	orders.StatusDelivered:      true,
	orders.StatusCancelled:      true,
}

func invalid(msg string) error {
	return &domain.ValidationError{Message: msg}
}
