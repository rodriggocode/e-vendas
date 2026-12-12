package products

import (
	"context"
	"e-vendas/internal/domain/products"
)

func (uc *ProductUseCase) GetProductByID(ctx context.Context, storeID, productID string) (*products.Product, error){
	return uc.repo.GetProductByID(ctx, storeID, productID)
}