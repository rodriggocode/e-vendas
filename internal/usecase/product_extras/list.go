package product_extras

import (
	"context"

	"e-vendas/internal/domain/product_extras"
)

func (uc *ProductExtraUseCase) ListProductExtras(ctx context.Context, storeID, productID string, onlyActive bool) ([]product_extras.ProductExtra, error) {
	return uc.repo.ListProductExtras(ctx, storeID, productID, onlyActive)
}
