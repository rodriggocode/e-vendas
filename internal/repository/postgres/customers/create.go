package customers

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/customers"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CustomerRepository struct {
	db *pgxpool.Pool
}

func NewCustomerRepository(db *pgxpool.Pool) *CustomerRepository {
	return &CustomerRepository{db: db}
}

const customerColumns = `id, store_id, user_id, name,
	COALESCE(phone, ''), COALESCE(email, ''), COALESCE(cpf_cnpj, ''),
	active, created_at, updated_at`

type customerScanner interface {
	Scan(dest ...any) error
}

func scanCustomer(s customerScanner) (*customers.Customer, error) {
	c := &customers.Customer{}
	var userID pgtype.Int4
	err := s.Scan(&c.ID, &c.StoreID, &userID, &c.Name,
		&c.Phone, &c.Email, &c.CpfCnpj, &c.Active, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if userID.Valid {
		v := int(userID.Int32)
		c.UserID = &v
	}
	return c, nil
}

// mapCustomerErr: email/telefone/documento duplicado NESTA loja (índices
// parciais da 000019) vira conflito; loja inexistente (FK) vira not found.
func mapCustomerErr(ctx context.Context, op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			return domain.ErrNotFound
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

func (repo *CustomerRepository) CreateCustomer(ctx context.Context, storeID string, customer *customers.Customer) error {
	created, err := scanCustomer(repo.db.QueryRow(ctx, `
		INSERT INTO customers (store_id, name, phone, email, cpf_cnpj)
		VALUES ($1::uuid, $2, NULLIF($3, ''), NULLIF($4, ''), NULLIF($5, ''))
		RETURNING `+customerColumns, storeID, customer.Name,
		customer.Phone, customer.Email, customer.CpfCnpj))
	if err != nil {
		return mapCustomerErr(ctx, "customers.create", err)
	}
	*customer = *created
	return nil
}
