package stores

import (
	"context"
	"encoding/json"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (repo *StoreRepository) GetStoreByID(ctx context.Context, storeID string) (*stores.Store, error) {
	store := &stores.Store{}

	var openingHours string
	var status string
	var prepTime, deliveryTime pgtype.Int4

	err := repo.db.QueryRow(ctx, `
		SELECT id, name, slug,
			COALESCE(description, ''), COALESCE(whatsapp, ''),
			COALESCE(address_line, ''), COALESCE(neighborhood, ''),
			COALESCE(city, ''), COALESCE(state, ''), COALESCE(logo_url, ''),
			COALESCE(opening_hours::text, ''),
			accepts_pickup, accepts_delivery,
			delivery_fee_cents, min_order_cents,
			prep_time_min, delivery_time_min,
			COALESCE(pix_key, ''), COALESCE(payment_instructions, ''),
			accepted_payment_methods,
			status, COALESCE(rejection_reason, ''), paused,
			created_at, updated_at
		FROM stores WHERE id = $1::uuid`, storeID,
	).Scan(&store.ID, &store.Name, &store.Slug,
		&store.Description, &store.WhatsApp,
		&store.AddressLine, &store.Neighborhood,
		&store.City, &store.State, &store.LogoURL,
		&openingHours,
		&store.AcceptsPickup, &store.AcceptsDelivery,
		&store.DeliveryFeeCents, &store.MinOrderCents,
		&prepTime, &deliveryTime,
		&store.PixKey, &store.PaymentInstructions,
		&store.AcceptedPaymentMethods,
		&status, &store.RejectionReason, &store.Paused,
		&store.CreatedAt, &store.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, postgres.ErroDB(ctx, "stores.get_by_id", err)
	}

	if openingHours != "" {
		store.OpeningHours = json.RawMessage(openingHours)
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

	return store, nil
}