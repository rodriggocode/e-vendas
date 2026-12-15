package product_extras

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgconn"
)

// DeactivateProductExtra desliga o adicional em vez de apagar: pedido antigo
// continua apontando para o registro pelo snapshot feito na criacao do pedido.
func (repo *ProductExtraRepository) DeactivateProductExtra(ctx context.Context, storeID, productID, extraID string) error {
	tag, err := repo.db.Exec(ctx,
		`UPDATE product_extras SET active = false WHERE id = $1::uuid AND store_id = $2::uuid AND product_id = $3::uuid`,
		extraID, storeID, productID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return &domain.ValidationError{Message: "id invalido"}
		}
		return postgres.ErroDB(ctx, "product_extras.delete", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
