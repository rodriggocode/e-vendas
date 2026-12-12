package products

import (
	"context"
	"e-vendas/internal/domain/products"
	"strings"
)

func (uc *ProductUseCase) ListProducts(ctx context.Context, storeID string, page, perPage int, search string) ([]products.Product, int, int, int, error){

	if page < 1 {
		page = 1
	}
	
	if perPage < 1 {
		perPage = 20
	}
	
	if perPage > 100{
		perPage = 100
	}
	
	items, total, err := uc.repo.ListProducts(ctx, storeID, page, perPage, strings.TrimSpace(search))
	return items, total, page, perPage, err
	
}