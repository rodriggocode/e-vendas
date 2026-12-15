package product_extras

import (
	"context"
	"strings"

	"e-vendas/internal/domain/product_extras"
)

type UpdateInput struct {
	Name       string
	PriceCents int64
	SortOrder  int
	Active     bool
}

func (uc *ProductExtraUseCase) UpdateProductExtra(ctx context.Context, storeID, productID, extraID string, in UpdateInput) (*product_extras.ProductExtra, error) {
	extra := &product_extras.ProductExtra{
		StoreID:    storeID,
		ProductID:  productID,
		Name:       strings.TrimSpace(in.Name),
		PriceCents: in.PriceCents,
		Active:     in.Active,
		SortOrder:  in.SortOrder,
	}

	if err := validateProductExtra(extra); err != nil {
		return nil, err
	}

	if err := uc.repo.UpdateProductExtra(ctx, storeID, productID, extraID, extra); err != nil {
		return nil, err
	}

	return extra, nil
}
