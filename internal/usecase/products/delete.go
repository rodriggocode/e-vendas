package products

import "context"

func(uc *ProductUseCase) DeleteProduct(ctx context.Context, storeID, productID string) error{
	return uc.repo.DeleteProduct(ctx, storeID, productID)
}