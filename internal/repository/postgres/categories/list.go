package categories

import (
	"context"

	"e-vendas/internal/domain/categories"
	"e-vendas/internal/repository/postgres"
)

func (repo *CategoryRepository) listCategories(ctx context.Context, activeOnly bool) ([]categories.Category, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT `+categoryColumns+`
		FROM categories
		WHERE (NOT $1 OR active)
		ORDER BY sort_order ASC, name ASC`, activeOnly)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "categories.list", err)
	}
	defer rows.Close()

	out := make([]categories.Category, 0)
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, postgres.ErroDB(ctx, "categories.list.scan", err)
		}
		out = append(out, *c)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "categories.list.rows", err)
	}
	return out, nil
}

func (repo *CategoryRepository) ListCategories(ctx context.Context) ([]categories.Category, error) {
	return repo.listCategories(ctx, false)
}

func (repo *CategoryRepository) ListActiveCategories(ctx context.Context) ([]categories.Category, error) {
	return repo.listCategories(ctx, true)
}
