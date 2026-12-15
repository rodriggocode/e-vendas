package customers

import (
	"context"

	"e-vendas/internal/domain/customers"
)

func (uc *CustomerUseCase) ListCustomers(ctx context.Context, storeID string) ([]customers.Customer, error) {
	return uc.repo.ListCustomers(ctx, storeID)
}
