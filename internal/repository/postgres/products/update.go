package products

import (
	"context"

	"e-vendas/internal/domain/products"
)

func (repo *ProductRepository) UpdateProduct(ctx context.Context, storeID, productID string, product *products.Product) error {
	updated, err := scanProduct(repo.db.QueryRow(ctx, `
		UPDATE products SET
			category_id = $3::uuid, name = $4,
			description = NULLIF($5, ''), sku = NULLIF($6, ''),
			price_cents = $7, stock_quantity = $8, active = $9
		WHERE id = $1::uuid AND store_id = $2::uuid
		RETURNING `+productColumns,
		productID, storeID, product.CategoryID, product.Name,
		product.Description, product.SKU, product.PriceCents,
		product.StockQuantity, product.Active))
	if err != nil {
		return mapProductErr(ctx, "products.update", err)
	}
	*product = *updated
	return nil
}
