package customers

import (
	"context"
	"strings"

	"e-vendas/internal/domain/customers"
)

type UpdateInput struct {
	Name    string
	Phone   string
	Email   string
	CpfCnpj string
	Active  bool
}

func (uc *CustomerUseCase) UpdateCustomer(ctx context.Context, storeID, customerID string, in UpdateInput) (*customers.Customer, error) {
	customer := &customers.Customer{
		StoreID: storeID,
		Name:    strings.TrimSpace(in.Name),
		Phone:   strings.TrimSpace(in.Phone),
		Email:   strings.ToLower(strings.TrimSpace(in.Email)),
		CpfCnpj: normalizeCpfCnpj(in.CpfCnpj),
		Active:  in.Active,
	}

	if err := validateCustomer(customer); err != nil {
		return nil, err
	}

	if err := uc.repo.UpdateCustomer(ctx, storeID, customerID, customer); err != nil {
		return nil, err
	}

	return customer, nil
}
