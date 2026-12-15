package orders

import (
	"context"

	"e-vendas/internal/domain/orders"
	"e-vendas/internal/repository/postgres"
)

// GetOrderByUser é o acompanhamento do cliente: só o dono (user_id do
// token) enxerga o pedido; pedido de outro usuário volta ErrNotFound.
func (repo *OrderRepository) GetOrderByUser(ctx context.Context, userID int, orderID string) (*orders.Order, error) {
	o, err := scanOrder(repo.db.QueryRow(ctx, `
		SELECT `+orderColumns+`
		`+orderFrom+`
		JOIN customers c ON c.id = o.customer_id AND c.user_id = $2
		WHERE o.id = $1::uuid`, orderID, userID))
	if err != nil {
		return nil, mapOrderErr(ctx, "orders.get_by_user", err)
	}
	if err := repo.loadDetail(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

// GetOrderByStore é o detalhe no painel do lojista (com itens e timeline).
func (repo *OrderRepository) GetOrderByStore(ctx context.Context, storeID, orderID string) (*orders.Order, error) {
	o, err := scanOrder(repo.db.QueryRow(ctx, `
		SELECT `+orderColumns+`
		`+orderFrom+`
		WHERE o.id = $1::uuid AND o.store_id = $2::uuid`, orderID, storeID))
	if err != nil {
		return nil, mapOrderErr(ctx, "orders.get_by_store", err)
	}
	if err := repo.loadDetail(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

// loadDetail carrega itens (com extras snapshot) e a timeline de status.
func (repo *OrderRepository) loadDetail(ctx context.Context, o *orders.Order) error {
	rows, err := repo.db.Query(ctx, `
		SELECT id, order_id, product_id, store_id, product_name, quantity,
			COALESCE(notes, ''), unit_price_cents, color, size, fulfillment_type, created_at
		FROM order_items WHERE order_id = $1::uuid AND store_id = $2::uuid ORDER BY created_at, id`, o.ID, o.StoreID)
	if err != nil {
		return postgres.ErroDB(ctx, "orders.detail.items", err)
	}
	items := make([]orders.OrderItem, 0)
	byID := map[string]int{}
	for rows.Next() {
		var item orders.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.StoreID, &item.ProductName,
			&item.Quantity, &item.Notes, &item.UnitPriceCents, &item.Color, &item.Size, &item.FulfillmentType, &item.CreatedAt); err != nil {
			rows.Close()
			return postgres.ErroDB(ctx, "orders.detail.items.scan", err)
		}
		byID[item.ID] = len(items)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return postgres.ErroDB(ctx, "orders.detail.items.rows", err)
	}
	rows.Close()

	erows, err := repo.db.Query(ctx, `
		SELECT id, order_id, order_item_id, store_id, product_id, COALESCE(product_extra_id::text, ''),
			name, unit_price_cents, quantity, created_at
		FROM order_item_extras WHERE order_id = $1::uuid AND store_id = $2::uuid ORDER BY created_at, id`, o.ID, o.StoreID)
	if err != nil {
		return postgres.ErroDB(ctx, "orders.detail.extras", err)
	}
	for erows.Next() {
		var extra orders.OrderItemExtra
		if err := erows.Scan(&extra.ID, &extra.OrderID, &extra.OrderItemID, &extra.StoreID, &extra.ProductID,
			&extra.ProductExtraID, &extra.Name, &extra.UnitPriceCents, &extra.Quantity, &extra.CreatedAt); err != nil {
			erows.Close()
			return postgres.ErroDB(ctx, "orders.detail.extras.scan", err)
		}
		if idx, ok := byID[extra.OrderItemID]; ok {
			items[idx].Extras = append(items[idx].Extras, extra)
		}
	}
	if err := erows.Err(); err != nil {
		erows.Close()
		return postgres.ErroDB(ctx, "orders.detail.extras.rows", err)
	}
	erows.Close()
	o.Items = items

	hrows, err := repo.db.Query(ctx, `
		SELECT id, order_id, store_id, from_status, to_status, changed_by_user_id,
			COALESCE(note, ''), created_at
		FROM order_status_history WHERE order_id = $1::uuid AND store_id = $2::uuid ORDER BY created_at, id`, o.ID, o.StoreID)
	if err != nil {
		return postgres.ErroDB(ctx, "orders.detail.history", err)
	}
	defer hrows.Close()

	history := make([]orders.OrderStatusHistory, 0)
	for hrows.Next() {
		var h orders.OrderStatusHistory
		if err := hrows.Scan(&h.ID, &h.OrderID, &h.StoreID, &h.FromStatus, &h.ToStatus,
			&h.ChangedByUserID, &h.Note, &h.CreatedAt); err != nil {
			return postgres.ErroDB(ctx, "orders.detail.history.scan", err)
		}
		history = append(history, h)
	}
	if err := hrows.Err(); err != nil {
		return postgres.ErroDB(ctx, "orders.detail.history.rows", err)
	}
	o.History = history
	return nil
}
