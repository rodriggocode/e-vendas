package stores

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (repo *StoreRepository) UpdateStore(ctx context.Context, storeID string, store *stores.Store) error {

	var openingHours string
	var status string
	var prepTime, deliveryTime pgtype.Int4

	err := repo.db.QueryRow(ctx, `
		UPDATE stores SET
			name = $1,
			description = NULLIF($2, ''),
			whatsapp = $3,
			address_line = NULLIF($4, ''),
			neighborhood = NULLIF($5, ''),
			city = $6,
			state = $7,
			accepts_pickup = $8,
			accepts_delivery = $9,
			accepted_payment_methods = $10,
			pix_key = NULLIF($11, ''),
			pix_key_type = NULLIF($12, ''),
			logo_url = NULLIF($13, '')
		WHERE id = $14::uuid
		RETURNING id, name, slug,
			COALESCE(description, ''), COALESCE(whatsapp, ''),
			COALESCE(address_line, ''), COALESCE(neighborhood, ''),
			COALESCE(city, ''), COALESCE(state, ''), COALESCE(logo_url, ''),
			COALESCE(opening_hours::text, ''),
			accepts_pickup, accepts_delivery,
			delivery_fee_cents, min_order_cents,
			prep_time_min, delivery_time_min,
			COALESCE(pix_key, ''), COALESCE(pix_key_type, ''), COALESCE(payment_instructions, ''),
			accepted_payment_methods,
			status, COALESCE(rejection_reason, ''), paused,
			created_at, updated_at`,
		store.Name, store.Description, store.WhatsApp,
		store.AddressLine, store.Neighborhood,
		store.City, store.State,
		store.AcceptsPickup, store.AcceptsDelivery,
		store.AcceptedPaymentMethods, store.PixKey, store.PixKeyType, store.LogoURL, storeID,
	).Scan(&store.ID, &store.Name, &store.Slug,
		&store.Description, &store.WhatsApp,
		&store.AddressLine, &store.Neighborhood,
		&store.City, &store.State, &store.LogoURL,
		&openingHours,
		&store.AcceptsPickup, &store.AcceptsDelivery,
		&store.DeliveryFeeCents, &store.MinOrderCents,
		&prepTime, &deliveryTime,
		&store.PixKey, &store.PixKeyType, &store.PaymentInstructions,
		&store.AcceptedPaymentMethods,
		&status, &store.RejectionReason, &store.Paused,
		&store.CreatedAt, &store.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}

	if err != nil {
		return mapErr(ctx, "stores.update", err)
	}

	if openingHours != "" {
		store.OpeningHours = json.RawMessage(openingHours)
	} else {
		store.OpeningHours = nil
	}

	if prepTime.Valid {
		v := int(prepTime.Int32)
		store.PrepTimeMin = &v
	}

	if deliveryTime.Valid {
		v := int(deliveryTime.Int32)
		store.DeliveryTimeMin = &v
	}

	store.Status = stores.StoreStatus(status)

	return nil

}
