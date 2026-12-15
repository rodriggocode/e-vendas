package customers

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/customers"
)

type CustomerUseCase struct {
	repo customers.Repository
}

func NewCustomerUseCase(repo customers.Repository) *CustomerUseCase {
	return &CustomerUseCase{repo: repo}
}

type CreateInput struct {
	Name  string
	Phone string
	Email string
	TaxID string
}

func (uc *CustomerUseCase) CreateCustomer(ctx context.Context, storeID string, in CreateInput) (*customers.Customer, error) {
	customer := &customers.Customer{
		StoreID: storeID,
		Name:    strings.TrimSpace(in.Name),
		Phone:   strings.TrimSpace(in.Phone),
		Email:   strings.ToLower(strings.TrimSpace(in.Email)),
		TaxID:   strings.TrimSpace(in.TaxID),
		Active:  true,
	}

	if err := validateCustomer(customer); err != nil {
		return nil, err
	}

	if err := uc.repo.CreateCustomer(ctx, storeID, customer); err != nil {
		return nil, err
	}

	return customer, nil
}

func validateCustomer(c *customers.Customer) error {
	if n := utf8.RuneCountInString(c.Name); n < 2 || n > 255 {
		return &domain.ValidationError{Message: "nome deve ter entre 2 e 255 caracteres"}
	}

	if c.Email != "" {
		if _, err := mail.ParseAddress(c.Email); err != nil {
			return &domain.ValidationError{Message: "email invalido"}
		}
	}

	if len(c.Email) > 255 || len(c.Phone) > 255 || len(c.TaxID) > 255 {
		return &domain.ValidationError{Message: "algum campo excede o tamanho permitido"}
	}

	return nil
}
