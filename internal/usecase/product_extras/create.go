package product_extras

import (
	"context"
	"strings"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/product_extras"
)

type ProductExtraUseCase struct {
	repo product_extras.Repository
}

func NewProductExtraUseCase(repo product_extras.Repository) *ProductExtraUseCase {
	return &ProductExtraUseCase{repo: repo}
}

type CreateInput struct {
	Name       string
	PriceCents int64
	SortOrder  int
}

func (uc *ProductExtraUseCase) CreateProductExtra(ctx context.Context, storeID, productID string, in CreateInput) (*product_extras.ProductExtra, error) {
	extra := &product_extras.ProductExtra{
		StoreID:    storeID,
		ProductID:  productID,
		Name:       strings.TrimSpace(in.Name),
		PriceCents: in.PriceCents,
		Active:     true,
		SortOrder:  in.SortOrder,
	}

	if err := validateProductExtra(extra); err != nil {
		return nil, err
	}

	if err := uc.repo.CreateProductExtra(ctx, storeID, productID, extra); err != nil {
		return nil, err
	}

	return extra, nil
}

func validateProductExtra(e *product_extras.ProductExtra) error {
	if n := utf8.RuneCountInString(e.Name); n < 2 || n > 120 {
		return &domain.ValidationError{Message: "nome deve ter entre 2 e 120 caracteres"}
	}

	if e.PriceCents < 0 {
		return &domain.ValidationError{Message: "preco nao pode ser negativo"}
	}

	if e.SortOrder < 0 {
		return &domain.ValidationError{Message: "ordem nao pode ser negativa"}
	}

	return nil
}
