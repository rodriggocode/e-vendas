package orders

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/orders"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
)

var statusTimeColumn = map[string]string{
	orders.StatusConfirmed:      "confirmed_at",
	orders.StatusPreparing:      "preparing_at",
	orders.StatusReady:          "ready_at",
	orders.StatusOutForDelivery: "out_for_delivery_at",
	orders.StatusDelivered:      "delivered_at",
	orders.StatusCancelled:      "cancelled_at",
}

// UpdateOrderStatus move o pedido na mesma transação: status+timestamp,
// histórico (timeline do cliente), estoque de volta se cancelar e os
// avisos ao cliente (outbox) nas mudanças que importam.
func (repo *OrderRepository) UpdateOrderStatus(ctx context.Context, storeID, orderID string, changedByUserID int, toStatus, note string) (*orders.Order, error) {
	col, ok := statusTimeColumn[toStatus]
	if !ok {
		return nil, validation("status invalido")
	}

	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "orders.status.begin", err)
	}
	defer tx.Rollback(ctx)

	var fromStatus, fulfillment, customerID string
	err = tx.QueryRow(ctx, `
		SELECT status, fulfillment_type, customer_id FROM orders
		WHERE id = $1::uuid AND store_id = $2::uuid FOR UPDATE`, orderID, storeID).
		Scan(&fromStatus, &fulfillment, &customerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, mapOrderErr(ctx, "orders.status.current", err)
	}
	if !orders.CanTransition(fromStatus, toStatus, fulfillment) {
		return nil, validation("transicao de status nao permitida")
	}

	// col vem do mapa fixo acima (nunca de input do usuário).
	if toStatus == orders.StatusCancelled && note != "" {
		_, err = tx.Exec(ctx, `UPDATE orders SET status = $3, `+col+` = CURRENT_TIMESTAMP, cancel_reason = $4
			WHERE id = $1::uuid AND store_id = $2::uuid`, orderID, storeID, toStatus, note)
	} else {
		_, err = tx.Exec(ctx, `UPDATE orders SET status = $3, `+col+` = CURRENT_TIMESTAMP
			WHERE id = $1::uuid AND store_id = $2::uuid`, orderID, storeID, toStatus)
	}
	if err != nil {
		return nil, mapOrderErr(ctx, "orders.status.update", err)
	}

	if toStatus == orders.StatusCancelled {
		if _, err := tx.Exec(ctx, `
			UPDATE products p SET stock_quantity = p.stock_quantity + oi.quantity
			FROM order_items oi
			WHERE oi.order_id = $1::uuid AND oi.store_id = $2::uuid
			  AND p.id = oi.product_id AND p.store_id = oi.store_id AND p.stock_quantity IS NOT NULL`,
			orderID, storeID); err != nil {
			return nil, mapOrderErr(ctx, "orders.status.restock", err)
		}
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO order_status_history (order_id, store_id, from_status, to_status, changed_by_user_id, note)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, NULLIF($6, ''))`,
		orderID, storeID, fromStatus, toStatus, changedByUserID, note); err != nil {
		return nil, mapOrderErr(ctx, "orders.status.history", err)
	}

	if orders.NotifyOn(toStatus) {
		var phone, email string
		err := tx.QueryRow(ctx, `SELECT COALESCE(phone, ''), COALESCE(email, '') FROM customers WHERE id = $1::uuid`, customerID).
			Scan(&phone, &email)
		if err != nil {
			return nil, mapOrderErr(ctx, "orders.status.customer", err)
		}
		if err := insertNotifications(ctx, tx, orderID, storeID, customerID, phone, email, toStatus, toStatus); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, postgres.ErroDB(ctx, "orders.status.commit", err)
	}
	return repo.GetOrderByStore(ctx, storeID, orderID)
}
