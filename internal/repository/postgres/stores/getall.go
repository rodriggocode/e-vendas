package stores

import (
	"context"
	"encoding/json"

	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgtype"
)

func (repo *StoreRepository) ListByUser(ctx context.Context, userID int) ([]stores.MemberStore, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT s.id, s.name, s.slug,
			COALESCE(s.description, ''), COALESCE(s.whatsapp, ''),
			COALESCE(s.address_line, ''), COALESCE(s.neighborhood, ''),
			COALESCE(s.city, ''), COALESCE(s.state, ''), COALESCE(s.logo_url, ''),
			COALESCE(s.opening_hours::text, ''),
			s.accepts_pickup, s.accepts_delivery,
			s.delivery_fee_cents, s.min_order_cents,
			s.prep_time_min, s.delivery_time_min,
			COALESCE(s.pix_key, ''), COALESCE(s.pix_key_type, ''), COALESCE(s.payment_instructions, ''),
			s.accepted_payment_methods,
			s.status, COALESCE(s.rejection_reason, ''), s.paused,
			s.created_at, s.updated_at, su.role
		FROM stores s
		JOIN store_users su ON su.store_id = s.id
		WHERE su.user_id = $1
		ORDER BY s.created_at ASC`, userID)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "stores.list_by_user", err)
	}
	defer rows.Close()

	out := make([]stores.MemberStore, 0)
	for rows.Next() {
		var m stores.MemberStore
		var openingHours string
		var status string
		var prepTime, deliveryTime pgtype.Int4

		err := rows.Scan(
			&m.ID, &m.Name, &m.Slug,
			&m.Description, &m.WhatsApp,
			&m.AddressLine, &m.Neighborhood,
			&m.City, &m.State, &m.LogoURL,
			&openingHours,
			&m.AcceptsPickup, &m.AcceptsDelivery,
			&m.DeliveryFeeCents, &m.MinOrderCents,
			&prepTime, &deliveryTime,
			&m.PixKey, &m.PixKeyType, &m.PaymentInstructions,
			&m.AcceptedPaymentMethods,
			&status, &m.RejectionReason, &m.Paused,
			&m.CreatedAt, &m.UpdatedAt, &m.Role,
		)
		if err != nil {
			return nil, postgres.ErroDB(ctx, "stores.list_by_user", err)
		}

		if openingHours != "" {
			m.OpeningHours = json.RawMessage(openingHours)
		}
		if prepTime.Valid {
			v := int(prepTime.Int32)
			m.PrepTimeMin = &v
		}
		if deliveryTime.Valid {
			v := int(deliveryTime.Int32)
			m.DeliveryTimeMin = &v
		}
		m.Status = stores.StoreStatus(status)

		// Mesma regra do GET por ID: dados de pagamento e endereco
		// completo so para o dono; staff recebe a loja sem eles.
		if m.Role != stores.StoreRoleOwner {
			m.PixKey = ""
			m.PixKeyType = ""
			m.PaymentInstructions = ""
			m.AddressLine = ""
			m.Neighborhood = ""
		}

		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "stores.list_by_user", err)
	}

	return out, nil
}
