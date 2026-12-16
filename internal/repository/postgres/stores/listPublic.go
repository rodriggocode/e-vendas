package stores

import (
	"context"
	"strings"

	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
)

const publicStoreColumns = `s.id, s.name, s.slug,
	COALESCE(s.description, ''), COALESCE(s.whatsapp, ''),
	COALESCE(s.logo_url, ''), COALESCE(s.city, ''), COALESCE(s.state, ''),
	s.accepts_pickup, s.accepts_delivery, s.delivery_fee_cents,
	s.accepted_payment_methods, s.paused`

// ListPublicStores lista lojas ativas na visao publica (sem pix_key nem
// dados internos). Com categoria, so entram lojas que tem produto ativo
// numa categoria ativa com aquele slug OU nome (o front manda o nome
// exibido, ex.: "Construção").
func (repo *StoreRepository) ListPublicStores(ctx context.Context, category string) ([]stores.PublicStore, error) {
	category = strings.TrimSpace(category)
	query := `
		SELECT ` + publicStoreColumns + `
		FROM stores s
		WHERE s.status = $1`
	args := []any{string(stores.StoreStatusActive)}
	if category != "" {
		query += `
		AND EXISTS (
			SELECT 1 FROM products p
			JOIN categories c ON c.id = p.category_id AND c.active
			WHERE p.store_id = s.id AND p.active
			  AND (c.slug = lower($2) OR lower(c.name) = lower($2))
		)`
		args = append(args, category)
	}
	query += ` ORDER BY s.name`

	rows, err := repo.db.Query(ctx, query, args...)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "stores.list_public", err)
	}
	defer rows.Close()

	out := make([]stores.PublicStore, 0)
	for rows.Next() {
		var st stores.PublicStore
		if err := rows.Scan(&st.ID, &st.Name, &st.Slug, &st.Description, &st.WhatsApp,
			&st.LogoURL, &st.City, &st.State, &st.AcceptsPickup, &st.AcceptsDelivery,
			&st.DeliveryFeeCents, &st.AcceptedPaymentMethods, &st.Paused); err != nil {
			return nil, postgres.ErroDB(ctx, "stores.list_public.scan", err)
		}
		out = append(out, st)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "stores.list_public.rows", err)
	}
	return out, nil
}
