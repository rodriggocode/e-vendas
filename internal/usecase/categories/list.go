package categories

import (
	"context"

	"e-vendas/internal/domain/categories"
)

// ListCategories e a listagem do admin: todas, ativas e inativas.
func (uc *CategoryUseCase) ListCategories(ctx context.Context) ([]categories.Category, error) {
	return uc.repo.ListCategories(ctx)
}

// ListActiveCategories e a listagem publica: so categorias ativas.
func (uc *CategoryUseCase) ListActiveCategories(ctx context.Context) ([]categories.Category, error) {
	return uc.repo.ListActiveCategories(ctx)
}
