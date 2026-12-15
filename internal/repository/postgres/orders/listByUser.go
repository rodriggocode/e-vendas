package orders

import (
	"context"

	"e-vendas/internal/domain/orders"
	"e-vendas/internal/repository/postgres"
)

// ListOrdersByUser é o histórico de compras da conta logada: todos os
// pedidos de todas as lojas onde ela comprou, mais recentes primeiro.
// active=true: so em andamento (status fora de delivered/cancelled).
func (repo *OrderRepository) ListOrdersByUser(ctx context.Context, userID, page, perPage int, active bool) ([]orders.Order, int, error) {
	activeFilter := ""
	if active {
		activeFilter = `AND o.status NOT IN ('delivered', 'cancelled')`
	}
	rows, err := repo.db.Query(ctx, `
		SELECT `+orderColumns+`, COUNT(*) OVER() AS total
		`+orderFrom+`
		JOIN customers c ON c.id = o.customer_id AND c.user_id = $1
		`+activeFilter+`
		ORDER BY o.created_at DESC
		LIMIT $2 OFFSET $3`, userID, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, postgres.ErroDB(ctx, "orders.list_by_user", err)
	}
	defer rows.Close()

	out := make([]orders.Order, 0)
	total := 0
	for rows.Next() {
		var rowTotal int64
		o, err := scanOrder(rows, &rowTotal)
		if err != nil {
			return nil, 0, postgres.ErroDB(ctx, "orders.list_by_user.scan", err)
		}
		total = int(rowTotal)
		out = append(out, *o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, postgres.ErroDB(ctx, "orders.list_by_user.rows", err)
	}
	return out, total, nil
}
