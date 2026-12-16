package categories

import "context"

type Repository interface {
	CreateCategory(ctx context.Context, category *Category) error
	GetCategoryByID(ctx context.Context, id string) (*Category, error)
	ListCategories(ctx context.Context) ([]Category, error)
	ListActiveCategories(ctx context.Context) ([]Category, error)
	UpdateCategory(ctx context.Context, id string, category *Category) error
	// DeleteCategory apaga a categoria; o usecase garante antes (via
	// CountCategoryReferences) que ela nao tem produtos nem subcategorias.
	DeleteCategory(ctx context.Context, id string) error
	// CountCategoryReferences conta produtos e subcategorias que apontam
	// para a categoria (bloqueio do DELETE com 409).
	CountCategoryReferences(ctx context.Context, id string) (products int64, subcategories int64, err error)
}
