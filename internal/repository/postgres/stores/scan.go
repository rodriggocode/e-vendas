package stores

import (
	"encoding/json"

	"e-vendas/internal/domain/stores"
	"github.com/jackc/pgx/v5/pgtype"
)

const storeColumns = `id, name, slug,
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
	created_at, updated_at`

type storeScanner interface {
	Scan(dest ...any) error
}

// scanStore le as colunas de storeColumns; destinos extras (contagens
// da visao admin) podem vir depois dessas colunas na query.
func scanStore(s storeScanner, extra ...any) (*stores.Store, error) {
	store := &stores.Store{}
	var openingHours string
	var status string
	var prepTime, deliveryTime pgtype.Int4

	dests := []any{
		&store.ID, &store.Name, &store.Slug,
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
	}
	err := s.Scan(append(dests, extra...)...)
	if err != nil {
		return nil, err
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
