package customers

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgconn"
)

// DeactivateCustomer desliga o cliente em vez de apagar: orders referencia
// customers ON DELETE RESTRICT, e pedido antigo continua com seu cliente.
func (repo *CustomerRepository) DeactivateCustomer(ctx context.Context, storeID, customerID string) error {
	tag, err := repo.db.Exec(ctx,
		`UPDATE customers SET active = false WHERE id = $1::uuid AND store_id = $2::uuid`,
		customerID, storeID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return &domain.ValidationError{Message: "id invalido"}
		}
		return postgres.ErroDB(ctx, "customers.delete", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
