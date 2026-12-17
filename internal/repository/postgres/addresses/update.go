package addresses

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/addresses"

	"github.com/jackc/pgx/v5"
)

func (r *AddressRepository) UpdateAddress(ctx context.Context, a *addresses.Address, setLabel, setRecipientName, setAddressLine, setNumber, setComplement, setNeighborhood, setCity, setState, setPostalCode, setIsDefault bool) (*addresses.Address, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if setIsDefault && a.IsDefault {
		if _, err := tx.Exec(ctx, `
            UPDATE customer_addresses
            SET is_default = FALSE, updated_at = NOW()
            WHERE customer_id = $1 AND is_default = TRUE AND id <> $2
        `, a.CustomerID, a.ID); err != nil {
			return nil, err
		}
	}

	out := &addresses.Address{}
	err = tx.QueryRow(ctx, `
        UPDATE customer_addresses SET
            label = CASE WHEN $3 THEN $4 ELSE label END,
            recipient_name = CASE WHEN $5 THEN $6 ELSE recipient_name END,
            address_line = CASE WHEN $7 THEN $8 ELSE address_line END,
            number = CASE WHEN $9 THEN $10 ELSE number END,
            complement = CASE WHEN $11 THEN $12 ELSE complement END,
            neighborhood = CASE WHEN $13 THEN $14 ELSE neighborhood END,
            city = CASE WHEN $15 THEN $16 ELSE city END,
            state = CASE WHEN $17 THEN $18 ELSE state END,
            postal_code = CASE WHEN $19 THEN $20 ELSE postal_code END,
            is_default = CASE WHEN $21 THEN $22 ELSE is_default END,
            updated_at = NOW()
        WHERE id = $1 AND customer_id = $2
        RETURNING
            id, customer_id, COALESCE(label,''), COALESCE(recipient_name,''),
            address_line, number, COALESCE(complement,''),
            neighborhood, city, state, COALESCE(postal_code,''),
            is_default, created_at, updated_at
    `,
		a.ID, a.CustomerID,
		setLabel, nullIfEmpty(a.Label),
		setRecipientName, nullIfEmpty(a.RecipientName),
		setAddressLine, a.AddressLine,
		setNumber, a.Number,
		setComplement, nullIfEmpty(a.Complement),
		setNeighborhood, a.Neighborhood,
		setCity, a.City,
		setState, a.State,
		setPostalCode, nullIfEmpty(a.PostalCode),
		setIsDefault, a.IsDefault,
	).Scan(
		&out.ID, &out.CustomerID, &out.Label, &out.RecipientName,
		&out.AddressLine, &out.Number, &out.Complement,
		&out.Neighborhood, &out.City, &out.State, &out.PostalCode,
		&out.IsDefault, &out.CreatedAt, &out.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return out, nil
}
