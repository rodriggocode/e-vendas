package addresses

import (
	"context"

	"e-vendas/internal/domain/addresses"
)

func (r *AddressRepository) CreateAddress(ctx context.Context, a *addresses.Address) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if a.IsDefault {
		if _, err := tx.Exec(ctx, `
			UPDATE customer_addresses
			SET is_default = FALSE, updated_at = NOW()
			WHERE customer_id = $1 AND is_default = TRUE
		`, a.CustomerID); err != nil {
			return err
		}
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO customer_addresses (
			customer_id, label, recipient_name, address_line, number, complement,
			neighborhood, city, state, postal_code, is_default
		) VALUES (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11
		)
		RETURNING id, created_at, updated_at
	`,
		a.CustomerID, nullIfEmpty(a.Label), nullIfEmpty(a.RecipientName), a.AddressLine, a.Number, nullIfEmpty(a.Complement),
		a.Neighborhood, a.City, a.State, nullIfEmpty(a.PostalCode), a.IsDefault,
	).Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}
