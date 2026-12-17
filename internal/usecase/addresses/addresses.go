package addresses

import "e-vendas/internal/domain/addresses"

type AddressUseCase struct {
	repo addresses.Repository
}

func NewAddressUseCase(repo addresses.Repository) *AddressUseCase {
	return &AddressUseCase{repo: repo}
}
