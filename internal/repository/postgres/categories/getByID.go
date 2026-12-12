package categories

import (
	"context"

	"e-vendas/internal/domain/categories"
)

func (repo *CategoryRepository) GetCategoryByID(ctx context.Context, id string) (*categories.Category, error) {
	c, err := scanCategory(repo.db.QueryRow(ctx,
		`SELECT `+categoryColumns+` FROM categories WHERE id = $1::uuid`, id))
	if err != nil {
		return nil, mapCategoryErr(ctx, "categories.get_by_id", err)
	}
	return c, nil
}
