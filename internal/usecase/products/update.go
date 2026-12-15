package products

import (
	"context"
	"e-vendas/internal/domain/products"
	"strings"
)

type UpdateInput struct {
	CategoryID    string
	Name          string
	Description   string
	SKU           string
	PriceCents    int64
	StockQuantity *int
	Active        bool
	// Nil = mantem o cadastro atual; lista (mesmo vazia) = substitui.
	Images []string
	Colors []products.ProductColor
	Sizes  []string
}

func (uc *ProductUseCase) UpdateProduct(ctx context.Context, storeID, productID string, in UpdateInput)(*products.Product, error){

	product := &products.Product{
		StoreID: storeID, CategoryID: strings.TrimSpace(in.CategoryID),
		Name: strings.TrimSpace(in.Name), Description: strings.TrimSpace(in.Description),
		SKU: strings.TrimSpace(in.SKU), PriceCents: in.PriceCents,
		StockQuantity: in.StockQuantity, Active: in.Active,
		Images: in.Images, Colors: in.Colors, Sizes: in.Sizes,
	}
	
	if err := validateProduct(product); err != nil{
		return nil, err
	}
	
	if err := uc.repo.UpdateProduct(ctx, storeID, productID, product); err != nil{
		return nil, err
	}
	
	return product, nil
}