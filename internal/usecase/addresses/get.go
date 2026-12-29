package addresses

import (
	"context"
	"strings"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/addresses"
)

func (uc *AddressUseCase) GetAddress(ctx context.Context, customerID, addressID string) (*addresses.Address, error) {
	customerID = strings.TrimSpace(customerID)
	addressID = strings.TrimSpace(addressID)
	if customerID == "" || addressID == "" {
		return nil, &domain.ValidationError{Message: "endereco invalido"}
	}
	return uc.repo.GetAddress(ctx, customerID, addressID)
}
