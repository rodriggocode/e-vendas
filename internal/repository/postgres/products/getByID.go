package products

import (
	"context"

	"e-vendas/internal/domain/products"
)

func (repo *ProductRepository) GetProductByID(ctx context.Context, storeID, productID string) (*products.Product, error) {
	p, err := scanProduct(repo.db.QueryRow(ctx,
		`SELECT `+productColumns+` FROM products WHERE id = $1::uuid AND store_id = $2::uuid`,
		productID, storeID))
	if err != nil {
		return nil, mapProductErr(ctx, "products.get_by_id", err)
	}
	return p, nil
}
