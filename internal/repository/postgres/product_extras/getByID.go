package product_extras

import (
	"context"

	"e-vendas/internal/domain/product_extras"
)

func (repo *ProductExtraRepository) GetProductExtraByID(ctx context.Context, storeID, productID, extraID string) (*product_extras.ProductExtra, error) {
	e, err := scanProductExtra(repo.db.QueryRow(ctx,
		`SELECT `+productExtraColumns+` FROM product_extras WHERE id = $1::uuid AND store_id = $2::uuid AND product_id = $3::uuid`,
		extraID, storeID, productID))
	if err != nil {
		return nil, mapProductExtraErr(ctx, "product_extras.get_by_id", err)
	}
	return e, nil
}
