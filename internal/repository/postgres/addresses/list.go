package addresses

import (
	"context"

	"e-vendas/internal/domain/addresses"
)

func (r *AddressRepository) ListAddressesByCustomer(ctx context.Context, customerID string) ([]addresses.Address, error) {
	rows, err := r.db.Query(ctx, `
        SELECT
            id, customer_id, COALESCE(label, ''), COALESCE(recipient_name, ''),
            address_line, number, COALESCE(complement, ''),
            neighborhood, city, state, COALESCE(postal_code, ''),
            is_default, created_at, updated_at
        FROM customer_addresses
        WHERE customer_id = $1
        ORDER BY is_default DESC, created_at DESC
    `, customerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]addresses.Address, 0)
	for rows.Next() {
		var a addresses.Address
		if err := rows.Scan(
			&a.ID, &a.CustomerID, &a.Label, &a.RecipientName,
			&a.AddressLine, &a.Number, &a.Complement,
			&a.Neighborhood, &a.City, &a.State, &a.PostalCode,
			&a.IsDefault, &a.CreatedAt, &a.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
