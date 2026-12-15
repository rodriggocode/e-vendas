package orders

import (
	"context"

	"e-vendas/internal/domain/orders"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
)

// insertNotifications grava os avisos da mudança de status (outbox):
// whatsapp se o cliente tem telefone, e-mail se tem e-mail. Roda dentro
// da transação do pedido — o worker envia depois, sem travar a loja.
func insertNotifications(ctx context.Context, tx pgx.Tx, orderID, storeID, customerID, phone, email, event, toStatus string) error {
	if !orders.NotifyOn(toStatus) {
		return nil
	}
	rows := []struct{ channel, destination string }{}
	if phone != "" {
		rows = append(rows, struct{ channel, destination string }{"whatsapp", phone})
	}
	if email != "" {
		rows = append(rows, struct{ channel, destination string }{"email", email})
	}
	for _, rw := range rows {
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_notifications (order_id, store_id, customer_id, channel, destination, event, to_status)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7)
			ON CONFLICT (order_id, channel, to_status, destination) DO NOTHING`,
			orderID, storeID, customerID, rw.channel, rw.destination, event, toStatus); err != nil {
			return postgres.ErroDB(ctx, "orders.notifications.insert", err)
		}
	}
	return nil
}

// ClaimPendingEmailNotifications marca e-mails pendentes como processing
// e devolve o lote com o contexto do pedido para o worker enviar.
func (repo *OrderRepository) ClaimPendingEmailNotifications(ctx context.Context, limit int) ([]orders.PendingEmail, error) {
	if limit < 1 || limit > 100 {
		limit = 20
	}
	rows, err := repo.db.Query(ctx, `
		WITH claimed AS (
			SELECT n.id FROM order_notifications n
			WHERE n.channel = 'email' AND n.status = 'pending' AND n.available_at <= CURRENT_TIMESTAMP
			ORDER BY n.created_at
			LIMIT $1
			FOR UPDATE SKIP LOCKED
		), upd AS (
			UPDATE order_notifications n SET status = 'processing', updated_at = CURRENT_TIMESTAMP
			FROM claimed c WHERE n.id = c.id
			RETURNING n.id
		)
		SELECT u.id, n.order_id, o.number, o.tracking_code, s.name, n.destination, n.event, n.to_status
		FROM upd u
		JOIN order_notifications n ON n.id = u.id
		JOIN orders o ON o.id = n.order_id
		JOIN stores s ON s.id = n.store_id
		ORDER BY n.created_at`, limit)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "orders.notifications.claim", err)
	}
	defer rows.Close()

	out := make([]orders.PendingEmail, 0)
	for rows.Next() {
		var p orders.PendingEmail
		if err := rows.Scan(&p.NotificationID, &p.OrderID, &p.OrderNumber, &p.TrackingCode,
			&p.StoreName, &p.Destination, &p.Event, &p.ToStatus); err != nil {
			return nil, postgres.ErroDB(ctx, "orders.notifications.claim.scan", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "orders.notifications.claim.rows", err)
	}
	return out, nil
}

func (repo *OrderRepository) MarkNotificationSent(ctx context.Context, notificationID, providerMessageID string) error {
	if _, err := repo.db.Exec(ctx, `
		UPDATE order_notifications
		SET status = 'sent', sent_at = CURRENT_TIMESTAMP, provider_message_id = NULLIF($2, ''), last_error = NULL
		WHERE id = $1::uuid AND status = 'processing'`, notificationID, providerMessageID); err != nil {
		return postgres.ErroDB(ctx, "orders.notifications.sent", err)
	}
	return nil
}

// MarkNotificationRetry reagenda com backoff curto; na 3ª tentativa a
// notificação vira failed (visível no banco para suporte, sem retry infinito).
func (repo *OrderRepository) MarkNotificationRetry(ctx context.Context, notificationID, lastError string) error {
	if len(lastError) > 500 {
		lastError = lastError[:500]
	}
	if _, err := repo.db.Exec(ctx, `
		UPDATE order_notifications
		SET attempts = attempts + 1,
			last_error = NULLIF($2, ''),
			status = CASE WHEN attempts + 1 >= 3 THEN 'failed' ELSE 'pending' END,
			available_at = CURRENT_TIMESTAMP + INTERVAL '2 minutes'
		WHERE id = $1::uuid AND status = 'processing'`, notificationID, lastError); err != nil {
		return postgres.ErroDB(ctx, "orders.notifications.retry", err)
	}
	return nil
}
