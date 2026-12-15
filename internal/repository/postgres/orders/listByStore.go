package orders

import (
	"context"

	"e-vendas/internal/domain/orders"
	"e-vendas/internal/repository/postgres"
)

// ListOrdersByStore é o painel do lojista: pedidos da loja (filtro
// opcional por status), mais recentes primeiro.
func (repo *OrderRepository) ListOrdersByStore(ctx context.Context, storeID, status string, page, perPage int) ([]orders.Order, int, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT `+orderColumns+`, COUNT(*) OVER() AS total
		`+orderFrom+`
		WHERE o.store_id = $1::uuid AND ($4 = '' OR o.status = $4)
		ORDER BY o.created_at DESC
		LIMIT $2 OFFSET $3`, storeID, perPage, (page-1)*perPage, status)
	if err != nil {
		return nil, 0, postgres.ErroDB(ctx, "orders.list_by_store", err)
	}
	defer rows.Close()

	out := make([]orders.Order, 0)
	total := 0
	for rows.Next() {
		var rowTotal int64
		o, err := scanOrder(rows, &rowTotal)
		if err != nil {
			return nil, 0, postgres.ErroDB(ctx, "orders.list_by_store.scan", err)
		}
		total = int(rowTotal)
		out = append(out, *o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, postgres.ErroDB(ctx, "orders.list_by_store.rows", err)
	}
	return out, total, nil
}
