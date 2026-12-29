package addresses

import (
	"context"
	"e-vendas/internal/domain"
	"strings"
)

func (uc *AddressUseCase) DeleteAddress(ctx context.Context, customerID, addressID string) error {
	customerID = strings.TrimSpace(customerID)
	addressID = strings.TrimSpace(addressID)

	if customerID == "" || addressID == "" {
		return &domain.ValidationError{Message: "endereco invalido"}
	}

	return uc.repo.DeleteAddress(ctx, customerID, addressID)
}
