package customers

import (
	"context"

	"e-vendas/internal/domain/customers"
)

func (uc *CustomerUseCase) GetCustomerByID(ctx context.Context, storeID, customerID string) (*customers.Customer, error) {
	return uc.repo.GetCustomerByID(ctx, storeID, customerID)
}
