package orders

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/orders"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
)

// MarkPixPaymentPaid confirma manualmente um Pix estático recebido.
//
// O QR estático da loja não gera webhook: quem confirma é o lojista,
// depois de conferir a entrada do valor na conta. A operação é
// idempotente para um pedido já pago e grava a tentativa/auditoria em
// payments na mesma transação.
func (repo *OrderRepository) MarkPixPaymentPaid(ctx context.Context, storeID, orderID string, changedByUserID int) (*orders.Order, error) {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "orders.payment.confirm.begin", err)
	}
	defer tx.Rollback(ctx)

	var paymentMethod, paymentStatus, orderStatus, customerID string
	var totalCents int64
	err = tx.QueryRow(ctx, `
		SELECT payment_method, payment_status, status, total_cents, customer_id
		FROM orders
		WHERE id = $1::uuid AND store_id = $2::uuid
		FOR UPDATE`, orderID, storeID).Scan(&paymentMethod, &paymentStatus, &orderStatus, &totalCents, &customerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, mapOrderErr(ctx, "orders.payment.confirm.current", err)
	}
	if paymentMethod != "pix" {
		return nil, validation("pagamento nao e Pix")
	}
	if paymentStatus == orders.PaymentStatusPaid {
		return repo.GetOrderByStore(ctx, storeID, orderID)
	}
	if orderStatus == orders.StatusCancelled || paymentStatus == orders.PaymentStatusCancelled ||
		paymentStatus == orders.PaymentStatusRejected || paymentStatus == orders.PaymentStatusExpired ||
		paymentStatus == orders.PaymentStatusRefunded {
		return nil, validation("pagamento nao pode ser confirmado neste estado")
	}

	if _, err := tx.Exec(ctx, `
		UPDATE orders
		SET payment_status = $3, paid_at = COALESCE(paid_at, CURRENT_TIMESTAMP)
		WHERE id = $1::uuid AND store_id = $2::uuid`, orderID, storeID, orders.PaymentStatusPaid); err != nil {
		return nil, mapOrderErr(ctx, "orders.payment.confirm.update", err)
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO payments (order_id, store_id, provider, method, status, amount_cents, paid_at)
		VALUES ($1::uuid, $2::uuid, 'manual', 'pix', 'paid', $3, CURRENT_TIMESTAMP)`,
		orderID, storeID, totalCents); err != nil {
		return nil, mapOrderErr(ctx, "orders.payment.confirm.insert", err)
	}

	// Só agora o aviso de pedido recebido pode sair: antes da baixa, o Pix
	// ainda está apenas registrado/pendente.
	var customerPhone, customerEmail string
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(c.phone, ''), COALESCE(NULLIF(u.email, ''), COALESCE(c.email, ''), '')
		FROM customers c
		LEFT JOIN users u ON u.id = c.user_id
		WHERE c.id = $1::uuid`, customerID).Scan(&customerPhone, &customerEmail)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, mapOrderErr(ctx, "orders.payment.confirm.customer", err)
	}
	if err := insertNotifications(ctx, tx, orderID, storeID, customerID, customerPhone, customerEmail,
		orders.EventReceived, orderStatus); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, postgres.ErroDB(ctx, "orders.payment.confirm.commit", err)
	}
	return repo.GetOrderByStore(ctx, storeID, orderID)
}
