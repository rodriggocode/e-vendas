package customers

import "context"

// DeleteCustomer desativa o cliente (active=false); ver
// DeactivateCustomer no repository.
func (uc *CustomerUseCase) DeleteCustomer(ctx context.Context, storeID, customerID string) error {
	return uc.repo.DeactivateCustomer(ctx, storeID, customerID)
}
