package addresses

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/addresses"
	"errors"

	"github.com/jackc/pgx/v5"
)

func (r *AddressRepository) GetAddress(ctx context.Context, customerID, addressID string) (*addresses.Address, error) {
	a := &addresses.Address{}
	err := r.db.QueryRow(ctx, `
		SELECT
			id, customer_id, COALESCE(label, ''), COALESCE(recipient_name, ''),
			address_line, number, COALESCE(complement, ''),
			neighborhood, city, state, COALESCE(postal_code, ''),
			is_default, created_at, updated_at
		FROM customer_addresses
		WHERE id = $1 AND customer_id = $2
	`, addressID, customerID).Scan(
		&a.ID, &a.CustomerID, &a.Label, &a.RecipientName,
		&a.AddressLine, &a.Number, &a.Complement,
		&a.Neighborhood, &a.City, &a.State, &a.PostalCode,
		&a.IsDefault, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return a, nil
}
