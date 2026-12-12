package categories

import (
	"context"

	"e-vendas/internal/domain/categories"
)

func (repo *CategoryRepository) UpdateCategory(ctx context.Context, id string, category *categories.Category) error {
	updated, err := scanCategory(repo.db.QueryRow(ctx, `
		UPDATE categories SET
			parent_category_id = NULLIF($2, '')::uuid, name = $3,
			slug = $4, active = $5, sort_order = $6
		WHERE id = $1::uuid
		RETURNING `+categoryColumns,
		id, parentIDString(category), category.Name,
		category.Slug, category.Active, category.SortOrder))
	if err != nil {
		return mapCategoryErr(ctx, "categories.update", err)
	}
	*category = *updated
	return nil
}
