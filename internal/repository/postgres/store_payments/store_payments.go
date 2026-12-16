package store_payments

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_payments"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StorePaymentRepository struct {
	db *pgxpool.Pool
}

func NewStorePaymentRepository(db *pgxpool.Pool) *StorePaymentRepository {
	return &StorePaymentRepository{db: db}
}

const storePaymentColumns = `id, store_id, store_name, amount_cents, method,
	paid_at, COALESCE(notes, ''), registered_by, created_at, updated_at`

type storePaymentScanner interface {
	Scan(dest ...any) error
}

func scanStorePayment(s storePaymentScanner) (*store_payments.StorePayment, error) {
	p := &store_payments.StorePayment{}
	var storeID *string
	err := s.Scan(&p.ID, &storeID, &p.StoreName, &p.AmountCents, &p.Method,
		&p.PaidAt, &p.Notes, &p.RegisteredBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	p.StoreID = storeID
	return p, nil
}

// mapStorePaymentErr: id malformado vira validacao; loja inexistente
// (FK) vira not found — sem vazar alem disso.
func mapStorePaymentErr(ctx context.Context, op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "22P02":
			return &domain.ValidationError{Message: "id invalido"}
		case "23503":
			return domain.ErrNotFound
		case "23514":
			return &domain.ValidationError{Message: "valor ou metodo invalido"}
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return postgres.ErroDB(ctx, op, err)
}

// CreateStorePayment lanca o recebimento gravando o nome atual da
// loja como snapshot (o historico sobrevive a exclusao da loja).
func (repo *StorePaymentRepository) CreateStorePayment(ctx context.Context, registeredBy int, payment *store_payments.StorePayment) error {
	created, err := scanStorePayment(repo.db.QueryRow(ctx, `
		INSERT INTO store_payments (store_id, store_name, amount_cents, method, paid_at, notes, registered_by)
		SELECT s.id, s.name, $2, $3, $4, NULLIF($5, ''), $6
		FROM stores s WHERE s.id = $1::uuid
		RETURNING `+storePaymentColumns,
		payment.StoreID, payment.AmountCents, payment.Method, payment.PaidAt, payment.Notes, registeredBy))
	if err != nil {
		return mapStorePaymentErr(ctx, "store_payments.create", err)
	}
	*payment = *created
	return nil
}

// ListStorePayments lista recebimentos com filtros opcionais de loja
// e de mes (AAAA-MM), mais recentes primeiro.
func (repo *StorePaymentRepository) ListStorePayments(ctx context.Context, storeID, month string) ([]store_payments.StorePayment, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT `+storePaymentColumns+`
		FROM store_payments
		WHERE ($1 = '' OR store_id = $1::uuid)
		  AND ($2 = '' OR to_char(paid_at AT TIME ZONE 'America/Fortaleza', 'YYYY-MM') = $2)
		ORDER BY paid_at DESC, created_at DESC`, storeID, month)
	if err != nil {
		return nil, mapStorePaymentErr(ctx, "store_payments.list", err)
	}
	defer rows.Close()

	out := make([]store_payments.StorePayment, 0)
	for rows.Next() {
		p, err := scanStorePayment(rows)
		if err != nil {
			return nil, postgres.ErroDB(ctx, "store_payments.list.scan", err)
		}
		out = append(out, *p)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.list.rows", err)
	}
	return out, nil
}

// DeleteStorePayment estorna um lancamento do admin.
func (repo *StorePaymentRepository) DeleteStorePayment(ctx context.Context, paymentID string) error {
	tag, err := repo.db.Exec(ctx, `DELETE FROM store_payments WHERE id = $1::uuid`, paymentID)
	if err != nil {
		return mapStorePaymentErr(ctx, "store_payments.delete", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// SetMonthlyFee define a mensalidade acordada da loja.
func (repo *StorePaymentRepository) SetMonthlyFee(ctx context.Context, storeID string, monthlyFeeCents int64) error {
	tag, err := repo.db.Exec(ctx,
		`UPDATE stores SET monthly_fee_cents = $2 WHERE id = $1::uuid`, storeID, monthlyFeeCents)
	if err != nil {
		return mapStorePaymentErr(ctx, "store_payments.set_fee", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
