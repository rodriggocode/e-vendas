package product_extras

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/product_extras"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductExtraRepository struct {
	db *pgxpool.Pool
}

func NewProductExtraRepository(db *pgxpool.Pool) *ProductExtraRepository {
	return &ProductExtraRepository{db: db}
}

const productExtraColumns = `id, store_id, product_id, name,
	price_cents, active, sort_order, created_at, updated_at`

type productExtraScanner interface {
	Scan(dest ...any) error
}

func scanProductExtra(s productExtraScanner) (*product_extras.ProductExtra, error) {
	e := &product_extras.ProductExtra{}
	err := s.Scan(&e.ID, &e.StoreID, &e.ProductID, &e.Name,
		&e.PriceCents, &e.Active, &e.SortOrder, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return e, nil
}

// mapProductExtraErr classifica erros de escrita: nome duplicado no produto
// vira conflito; produto inexistente (ou de outra loja, pela FK composta)
// vira not found, sem vazar existencia entre lojas.
func mapProductExtraErr(ctx context.Context, op string, err error) error {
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

func (repo *ProductExtraRepository) CreateProductExtra(ctx context.Context, storeID, productID string, extra *product_extras.ProductExtra) error {
	created, err := scanProductExtra(repo.db.QueryRow(ctx, `
		INSERT INTO product_extras (store_id, product_id, name, price_cents, sort_order)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5)
		RETURNING `+productExtraColumns, storeID, productID, extra.Name,
		extra.PriceCents, extra.SortOrder))
	if err != nil {
		return mapProductExtraErr(ctx, "product_extras.create", err)
	}
	*extra = *created
	return nil
}
