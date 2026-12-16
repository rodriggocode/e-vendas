package stores

import (
	"context"

	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
)

// ListStoresForAdmin lista lojas para o painel do admin (fila de
// aprovacao): status vazio lista todas; preenchido filtra pela
// situacao (pending/active/suspended/rejected). Mais recentes primeiro.
// Cada linha vem com product_count e order_count da operacao.
func (repo *StoreRepository) ListStoresForAdmin(ctx context.Context, status string) ([]stores.AdminStore, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT `+storeColumns+`,
			(SELECT count(*) FROM products WHERE products.store_id = stores.id),
			(SELECT count(*) FROM orders WHERE orders.store_id = stores.id),
			stores.paused_by_system
		FROM stores
		WHERE ($1 = '' OR status = $1)
		ORDER BY created_at DESC`, status)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "stores.list_admin", err)
	}
	defer rows.Close()

	out := make([]stores.AdminStore, 0)
	for rows.Next() {
		var productCount, orderCount int64
		var pausedBySystem bool
		st, err := scanStore(rows, &productCount, &orderCount, &pausedBySystem)
		if err != nil {
			return nil, postgres.ErroDB(ctx, "stores.list_admin.scan", err)
		}
		out = append(out, stores.AdminStore{
			Store:          *st,
			ProductCount:   productCount,
			OrderCount:     orderCount,
			PausedBySystem: pausedBySystem,
		})
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "stores.list_admin.rows", err)
	}
	return out, nil
}
