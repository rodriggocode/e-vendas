package products

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/products"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

const productColumns = `id, store_id, category_id, name,
	COALESCE(description, ''), COALESCE(sku, ''), price_cents,
	stock_quantity, active, created_at, updated_at`

type productScanner interface {
	Scan(dest ...any) error
}

func scanProduct(s productScanner) (*products.Product, error) {
	p := &products.Product{}
	var stock pgtype.Int4
	err := s.Scan(&p.ID, &p.StoreID, &p.CategoryID, &p.Name,
		&p.Description, &p.SKU, &p.PriceCents,
		&stock, &p.Active, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if stock.Valid {
		v := int(stock.Int32)
		p.StockQuantity = &v
	}
	return p, nil
}

// mapProductErr classifica erros de escrita: SKU duplicado vira conflito,
// categoria inexistente/invalida vira erro de validacao.
func mapProductErr(ctx context.Context, op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			return &domain.ValidationError{Message: "categoria nao encontrada"}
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

func (repo *ProductRepository) CreateProduct(ctx context.Context, storeID string, product *products.Product) error {
	created, err := scanProduct(repo.db.QueryRow(ctx, `
		INSERT INTO products (store_id, category_id, name, description, sku, price_cents, stock_quantity)
		VALUES ($1::uuid, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, ''), $6, $7)
		RETURNING `+productColumns, storeID, product.CategoryID, product.Name,
		product.Description, product.SKU, product.PriceCents, product.StockQuantity))
	if err != nil {
		return mapProductErr(ctx, "products.create", err)
	}
	*product = *created
	return nil
}
