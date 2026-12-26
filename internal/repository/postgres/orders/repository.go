package orders

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/orders"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{db: db}
}

// orderColumns já traz nome/slug da loja (JOIN stores) para histórico e
// acompanhamento não precisarem de segunda consulta.
const orderColumns = `o.id, o.store_id, s.name, s.slug, o.customer_id, o.number,
	o.tracking_code, o.status, o.fulfillment_type, o.payment_method, o.payment_status,
	o.paid_at, o.subtotal_cents, o.discount_cents, o.shipping_cents, o.total_cents,
	COALESCE(o.notes, ''), o.shipping_address, o.change_for_cents, COALESCE(o.cancel_reason, ''),
	o.confirmed_at, o.preparing_at, o.ready_at, o.out_for_delivery_at, o.delivered_at,
	o.cancelled_at, o.created_at, o.updated_at, COALESCE(c.name, ''), COALESCE(c.phone, '')`

const orderFrom = `FROM orders o JOIN stores s ON s.id = o.store_id LEFT JOIN customers c ON c.id = o.customer_id `

type orderScanner interface {
	Scan(dest ...any) error
}

func timePtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

// scanOrder lê as colunas de orderColumns; extrasDestination recebe
// colunas a mais no fim da linha (ex.: o total da listagem paginada).
func scanOrder(s orderScanner, extrasDestination ...any) (*orders.Order, error) {
	o := &orders.Order{}
	var paidAt, confirmedAt, preparingAt, readyAt, outAt, deliveredAt, cancelledAt pgtype.Timestamptz
	var changeFor pgtype.Int8
	var addr []byte
	dest := []any{&o.ID, &o.StoreID, &o.StoreName, &o.StoreSlug, &o.CustomerID, &o.Number,
		&o.TrackingCode, &o.Status, &o.FulfillmentType, &o.PaymentMethod, &o.PaymentStatus,
		&paidAt, &o.SubtotalCents, &o.DiscountCents, &o.ShippingCents, &o.TotalCents,
		&o.Notes, &addr, &changeFor, &o.CancelReason,
		&confirmedAt, &preparingAt, &readyAt, &outAt, &deliveredAt, &cancelledAt,
		&o.CreatedAt, &o.UpdatedAt, &o.CustomerName, &o.CustomerPhone}
	dest = append(dest, extrasDestination...)
	err := s.Scan(dest...)
	if err != nil {
		return nil, err
	}
	o.PaidAt = timePtr(paidAt)
	o.ConfirmedAt = timePtr(confirmedAt)
	o.PreparingAt = timePtr(preparingAt)
	o.ReadyAt = timePtr(readyAt)
	o.OutForDeliveryAt = timePtr(outAt)
	o.DeliveredAt = timePtr(deliveredAt)
	o.CancelledAt = timePtr(cancelledAt)
	if changeFor.Valid {
		v := changeFor.Int64
		o.ChangeForCents = &v
		if o.PaymentMethod == "cash" {
			troco := v - o.TotalCents
			o.TrocoCents = &troco
		}
	}
	if len(addr) > 0 {
		o.ShippingAddress = json.RawMessage(addr)
	}
	return o, nil
}

// mapOrderErr classifica erros de escrita dos pedidos.
func mapOrderErr(ctx context.Context, op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			// FK composta estourada: produto/extra de outra loja nunca vaza.
			return &domain.ValidationError{Message: "item nao pertence a esta loja"}
		case "23514":
			return &domain.ValidationError{Message: "pedido invalido"}
		case "22001":
			return &domain.ValidationError{Message: "algum campo excede o tamanho permitido"}
		case "22P02":
			return &domain.ValidationError{Message: "id invalido"}
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return postgres.ErroDB(ctx, op, err)
}

func validation(msg string) error {
	return &domain.ValidationError{Message: msg}
}

// GetMyOrder retorna um pedido pelo ID.
func (repo *OrderRepository) GetMyOrder(ctx context.Context, orderID string) (*orders.Order, error) {
	var order orders.Order
	err := repo.db.QueryRow(ctx, `
		SELECT o.id, o.store_id, s.name, s.slug, o.customer_id, o.number,
			o.tracking_code, o.status, o.fulfillment_type, o.payment_method, o.payment_status,
			o.paid_at, o.subtotal_cents, o.discount_cents, o.shipping_cents, o.total_cents,
			COALESCE(o.notes, ''), o.shipping_address, o.change_for_cents, COALESCE(o.cancel_reason, ''),
			o.confirmed_at, o.preparing_at, o.ready_at, o.out_for_delivery_at, o.delivered_at,
			o.cancelled_at, o.created_at, o.updated_at, COALESCE(c.name, ''), COALESCE(c.phone, '')
		FROM orders o JOIN stores s ON s.id = o.store_id LEFT JOIN customers c ON c.id = o.customer_id
		WHERE o.id = $1
	`, orderID).Scan(
		&order.ID, &order.StoreID, &order.StoreName, &order.StoreSlug, &order.CustomerID, &order.Number,
		&order.TrackingCode, &order.Status, &order.FulfillmentType, &order.PaymentMethod, &order.PaymentStatus,
		&order.PaidAt, &order.SubtotalCents, &order.DiscountCents, &order.ShippingCents, &order.TotalCents,
		&order.Notes, &order.ShippingAddress, &order.ChangeForCents, &order.CancelReason,
		&order.ConfirmedAt, &order.PreparingAt, &order.ReadyAt, &order.OutForDeliveryAt, &order.DeliveredAt,
		&order.CancelledAt, &order.CreatedAt, &order.UpdatedAt, &order.CustomerName, &order.CustomerPhone,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, postgres.ErroDB(ctx, "orders.get_my_order", err)
	}
	return &order, nil
}

// CheckOrderHasReceiptItem verifica se o pedido tem item com tem_receita=true.
func (repo *OrderRepository) CheckOrderHasReceiptItem(ctx context.Context, orderID, storeID string) (bool, error) {
	var count int
	err := repo.db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM order_items oi
		JOIN products p ON p.id = oi.product_id AND p.store_id = oi.store_id
		WHERE oi.order_id = $1 AND p.store_id = $2 AND p.tem_receita = true
	`, orderID, storeID).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// UpdateOrderReceipt atualiza a URL da receipt do pedido.
func (repo *OrderRepository) UpdateOrderReceipt(ctx context.Context, orderID, receiptURL string) error {
	_, err := repo.db.Exec(ctx, `UPDATE orders SET receipt_url = $1 WHERE id = $2`, receiptURL, orderID)
	if err != nil {
		return postgres.ErroDB(ctx, "orders.update_receipt", err)
	}
	return nil
}
