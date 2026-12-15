package product_extras

import "context"

// DeleteProductExtra desativa o adicional (active=false); ver
// DeactivateProductExtra no repository.
func (uc *ProductExtraUseCase) DeleteProductExtra(ctx context.Context, storeID, productID, extraID string) error {
	return uc.repo.DeactivateProductExtra(ctx, storeID, productID, extraID)
}
