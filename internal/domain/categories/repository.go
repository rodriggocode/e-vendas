package categories

import "context"

type Repository interface {
	CreateCategory(ctx context.Context, category *Category) error
	GetCategoryByID(ctx context.Context, id string) (*Category, error)
	ListCategories(ctx context.Context) ([]Category, error)
	ListActiveCategories(ctx context.Context) ([]Category, error)
	UpdateCategory(ctx context.Context, id string, category *Category) error
}
