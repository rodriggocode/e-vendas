package addresses

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/addresses"
	"strings"
)

func (uc *AddressUseCase) ListAddresses(ctx context.Context, customerID string) ([]addresses.Address, error) {
	customerID = strings.TrimSpace(customerID)
	if customerID == "" {
		return nil, &domain.ValidationError{Message: "customer_id e obrigatorio"}
	}

	return uc.repo.ListAddressesByCustomer(ctx, customerID)
}
