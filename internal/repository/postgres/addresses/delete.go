package addresses

import (
	"context"

	"e-vendas/internal/domain"
)

func (r *AddressRepository) DeleteAddress(ctx context.Context, customerID, addressID string) error {
	tag, err := r.db.Exec(ctx, `
        DELETE FROM customer_addresses
        WHERE id = $1 AND customer_id = $2
    `, addressID, customerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
