package product_extras

import (
	"context"
)

type Repository interface {
	CreateProductExtra(ctx context.Context, storeID, productID string, extra *ProductExtra) error
	ListProductExtras(ctx context.Context, storeID, productID string, onlyActive bool) ([]ProductExtra, error)
	GetProductExtraByID(ctx context.Context, storeID, productID, extraID string) (*ProductExtra, error)
	UpdateProductExtra(ctx context.Context, storeID, productID, extraID string, extra *ProductExtra) error
	DeactivateProductExtra(ctx context.Context, storeID, productID, extraID string) error
}
