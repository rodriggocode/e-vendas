package products

import (
	"context"

	"e-vendas/internal/domain/products"
	"e-vendas/internal/repository/postgres"
)

func (repo *ProductRepository) UpdateProduct(ctx context.Context, storeID string, productID string, product *products.Product) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return postgres.ErroDB(ctx, "products.update.begin", err)
	}
	defer tx.Rollback(ctx)

	// Variacoes sao substituidas SOMENTE quando a lista vem nao-nil
	// (nil = mantem o cadastro atual; lista vazia = limpa).
	inImages, inColors, inSizes := product.Images, product.Colors, product.Sizes

	updated, err := scanProduct(tx.QueryRow(ctx, `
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
	product.Images, product.Colors, product.Sizes = inImages, inColors, inSizes

	if inImages != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM product_images WHERE product_id = $1::uuid`, productID); err != nil {
			return postgres.ErroDB(ctx, "products.update.images.delete", err)
		}
	}
	if inColors != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM product_colors WHERE product_id = $1::uuid`, productID); err != nil {
			return postgres.ErroDB(ctx, "products.update.colors.delete", err)
		}
	}
	if inSizes != nil {
		if _, err := tx.Exec(ctx, `DELETE FROM product_sizes WHERE product_id = $1::uuid`, productID); err != nil {
			return postgres.ErroDB(ctx, "products.update.sizes.delete", err)
		}
	}
	if inImages != nil || inColors != nil || inSizes != nil {
		merged := &products.Product{Images: inImages, Colors: inColors, Sizes: inSizes}
		if err := insertVariations(ctx, tx, storeID, productID, merged); err != nil {
			return err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return postgres.ErroDB(ctx, "products.update.commit", err)
	}

	full, err := repo.GetProductByID(ctx, storeID, product.ID)
	if err == nil {
		*product = *full
	}
	return nil
}
