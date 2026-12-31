package orders

import "context"

// Repository é o contrato dos pedidos nas três visões:
// cliente criando/acompanhando (userID do token), histórico do cliente
// (todos os pedidos da conta) e painel do lojista (por loja).
type Repository interface {
	// CreateOrder grava pedido+itens+extras+histórico+avisos numa
	// transação só, recalculando preço/frete pelo banco. userID é o
	// cliente logado: o registro em customers (store_id, user_id) é
	// criado/atualizado ali dentro.
	CreateOrder(ctx context.Context, storeID string, userID int, order *Order) error

	// ListOrdersByUser é o histórico de compras da conta (todas as lojas).
	// active=true limita aos pedidos em andamento (nao entregues nem
	// cancelados) — o que o botao "Acompanhar pedido" do front consome.
	ListOrdersByUser(ctx context.Context, userID, page, perPage int, active bool) ([]Order, int, error)

	// GetOrderByUser é o acompanhamento: só devolve pedido do próprio
	// usuário (outro dono vira ErrNotFound, sem vazar existência).
	GetOrderByUser(ctx context.Context, userID int, orderID string) (*Order, error)

	// ListOrdersByStore é o painel do lojista, com filtro opcional de status.
	ListOrdersByStore(ctx context.Context, storeID, status string, page, perPage int) ([]Order, int, error)

	// ListOrdersBySeller é o histórico de pedidos de um vendedor
	// (user_id) na loja, com itens e timeline.
	ListOrdersBySeller(ctx context.Context, storeID string, sellerID int) ([]*Order, error)

	// GetOrderByStore é o detalhe no painel (itens, extras e timeline).
	GetOrderByStore(ctx context.Context, storeID, orderID string) (*Order, error)

	// UpdateOrderStatus avança o status na mesma transação do histórico
	// e dos avisos ao cliente (outbox).
	UpdateOrderStatus(ctx context.Context, storeID, orderID string, changedByUserID int, toStatus, note string) (*Order, error)

	// MarkPixPaymentPaid confirma manualmente o recebimento de um Pix
	// estático: pending -> paid, com paid_at e registro em payments.
	MarkPixPaymentPaid(ctx context.Context, storeID, orderID string, changedByUserID int) (*Order, error)

	// ClaimPendingEmailNotifications pega e-mails pendentes para envio
	// (o worker marca processing; whatsapp fica pendente até o provedor).
	ClaimPendingEmailNotifications(ctx context.Context, limit int) ([]PendingEmail, error)

	// MarkNotificationSent/Retry encerram a tentativa do worker:
	// Retry reagenda com backoff e vira failed após 3 tentativas.
	MarkNotificationSent(ctx context.Context, notificationID, providerMessageID string) error
	MarkNotificationRetry(ctx context.Context, notificationID, lastError string) error
}
