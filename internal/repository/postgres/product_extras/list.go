package product_extras

import (
	"context"

	"e-vendas/internal/domain/product_extras"
	"e-vendas/internal/repository/postgres"
)

func (repo *ProductExtraRepository) ListProductExtras(ctx context.Context, storeID, productID string, onlyActive bool) ([]product_extras.ProductExtra, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT `+productExtraColumns+`
		FROM product_extras
		WHERE store_id = $1::uuid AND product_id = $2::uuid AND ($3 OR active)
		ORDER BY sort_order ASC, created_at ASC`, storeID, productID, onlyActive)
	if err != nil {
		return nil, mapProductExtraErr(ctx, "product_extras.list", err)
	}
	defer rows.Close()

	out := make([]product_extras.ProductExtra, 0)
	for rows.Next() {
		e, err := scanProductExtra(rows)
		if err != nil {
			return nil, postgres.ErroDB(ctx, "product_extras.list.scan", err)
		}
		out = append(out, *e)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "product_extras.list.rows", err)
	}
	return out, nil
}
