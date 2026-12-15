package product_extras

import (
	"context"

	"e-vendas/internal/domain/product_extras"
)

func (repo *ProductExtraRepository) UpdateProductExtra(ctx context.Context, storeID, productID, extraID string, extra *product_extras.ProductExtra) error {
	updated, err := scanProductExtra(repo.db.QueryRow(ctx, `
		UPDATE product_extras SET
			name = $4, price_cents = $5, sort_order = $6, active = $7
		WHERE id = $1::uuid AND store_id = $2::uuid AND product_id = $3::uuid
		RETURNING `+productExtraColumns,
		extraID, storeID, productID, extra.Name, extra.PriceCents, extra.SortOrder, extra.Active))
	if err != nil {
		return mapProductExtraErr(ctx, "product_extras.update", err)
	}
	*extra = *updated
	return nil
}
