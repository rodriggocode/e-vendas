package categories

import (
	"context"
	"errors"

	"e-vendas/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

// CountCategoryReferences conta numa query so quantos produtos usam a
// categoria e quantas subcategorias apontam para ela.
func (repo *CategoryRepository) CountCategoryReferences(ctx context.Context, id string) (products int64, subcategories int64, err error) {
	err = repo.db.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM products WHERE category_id = $1::uuid),
			(SELECT count(*) FROM categories WHERE parent_category_id = $1::uuid)`,
		id).Scan(&products, &subcategories)
	if err != nil {
		return 0, 0, mapCategoryErr(ctx, "categories.count_references", err)
	}
	return products, subcategories, nil
}

// DeleteCategory apaga a categoria. Se um produto for criado entre a
// contagem do usecase e este DELETE, o FK ON DELETE RESTRICT vira
// conflito (23503) em vez de apagar com referencia quebrada.
func (repo *CategoryRepository) DeleteCategory(ctx context.Context, id string) error {
	tag, err := repo.db.Exec(ctx, `DELETE FROM categories WHERE id = $1::uuid`, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return domain.ErrConflict
		}
		return mapCategoryErr(ctx, "categories.delete", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
