package products

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgconn"
)

func (repo *ProductRepository) DeleteProduct(ctx context.Context, storeID, productID string) error {
	tag, err := repo.db.Exec(ctx,
		`DELETE FROM products WHERE id = $1::uuid AND store_id = $2::uuid`, productID, storeID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return domain.ErrConflict // tem pedido: desative em vez de apagar
		}
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return &domain.ValidationError{Message: "id invalido"}
		}
		return postgres.ErroDB(ctx, "products.delete", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
