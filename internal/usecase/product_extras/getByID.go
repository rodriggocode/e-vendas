package product_extras

import (
	"context"

	"e-vendas/internal/domain/product_extras"
)

func (uc *ProductExtraUseCase) GetProductExtraByID(ctx context.Context, storeID, productID, extraID string) (*product_extras.ProductExtra, error) {
	return uc.repo.GetProductExtraByID(ctx, storeID, productID, extraID)
}
