package categories

import (
	"context"

	"e-vendas/internal/domain/categories"
)

func (uc *CategoryUseCase) GetCategoryByID(ctx context.Context, id string) (*categories.Category, error) {
	return uc.repo.GetCategoryByID(ctx, id)
}
