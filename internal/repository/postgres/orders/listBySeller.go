package orders

import (
	"context"

	"e-vendas/internal/domain/orders"
)

// ListOrdersBySeller devolve os pedidos de um vendedor (user_id) na loja,
// com itens e timeline (loadDetail). Usado pelo fluxo de caixa por
// funcionário/vendedor (o pedido grava user_id = criador).
func (repo *OrderRepository) ListOrdersBySeller(ctx context.Context, storeID string, sellerID int) ([]*orders.Order, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT id FROM orders WHERE store_id = $1::uuid AND user_id = $2
		ORDER BY created_at DESC, id`, storeID, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]*orders.Order, 0, len(ids))
	for _, id := range ids {
		o, err := repo.GetOrderByStore(ctx, storeID, id)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}
