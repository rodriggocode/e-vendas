package products

import (
	"context"

	"e-vendas/internal/domain/products"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5/pgtype"
)

func (repo *ProductRepository) ListProducts(ctx context.Context, storeID string, page, perPage int, search string) ([]products.Product, int, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT `+productColumns+`, COUNT(*) OVER() AS total
		FROM products
		WHERE store_id = $1::uuid AND ($4 = '' OR name ILIKE '%' || $4 || '%')
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`, storeID, perPage, (page-1)*perPage, search)
	if err != nil {
		return nil, 0, mapProductErr(ctx, "products.list", err)
	}
	defer rows.Close()

	out := make([]products.Product, 0)
	total := 0
	for rows.Next() {
		var p products.Product
		var stock pgtype.Int4
		var rowTotal int64
		if err := rows.Scan(&p.ID, &p.StoreID, &p.CategoryID, &p.Name,
			&p.Description, &p.SKU, &p.PriceCents,
			&stock, &p.Active, &p.CreatedAt, &p.UpdatedAt, &p.TemReceita, &rowTotal); err != nil {
			return nil, 0, postgres.ErroDB(ctx, "products.list.scan", err)
		}
		if stock.Valid {
			v := int(stock.Int32)
			p.StockQuantity = &v
		}
		total = int(rowTotal)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, postgres.ErroDB(ctx, "products.list.rows", err)
	}
	if err := loadVariationsBatch(ctx, repo.db, out); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}
