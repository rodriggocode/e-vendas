package categories

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/categories"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CategoryRepository struct {
	db *pgxpool.Pool
}

func NewCategoryRepository(db *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{db: db}
}

const categoryColumns = `id, parent_category_id::text, name, slug, active, sort_order, created_at, updated_at`

type categoryScanner interface {
	Scan(dest ...any) error
}

func scanCategory(s categoryScanner) (*categories.Category, error) {
	c := &categories.Category{}
	var parent pgtype.Text
	err := s.Scan(&c.ID, &parent, &c.Name, &c.Slug,
		&c.Active, &c.SortOrder, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if parent.Valid {
		v := parent.String
		c.ParentCategoryID = &v
	}
	return c, nil
}

// mapCategoryErr classifica erros: slug duplicado vira conflito, pai
// inexistente/invalido vira erro de validacao, sem linhas vira nao encontrado.
func mapCategoryErr(ctx context.Context, op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			return &domain.ValidationError{Message: "categoria pai nao encontrada"}
		case "22001":
			return &domain.ValidationError{Message: "algum campo excede o tamanho permitido"}
		case "22P02":
			return &domain.ValidationError{Message: "id invalido"}
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return postgres.ErroDB(ctx, op, err)
}

func parentIDString(c *categories.Category) string {
	if c.ParentCategoryID == nil {
		return ""
	}
	return *c.ParentCategoryID
}

func (repo *CategoryRepository) CreateCategory(ctx context.Context, category *categories.Category) error {
	created, err := scanCategory(repo.db.QueryRow(ctx, `
		INSERT INTO categories (parent_category_id, name, slug, sort_order)
		VALUES (NULLIF($1, '')::uuid, $2, $3, $4)
		RETURNING `+categoryColumns, parentIDString(category), category.Name, category.Slug, category.SortOrder))
	if err != nil {
		return mapCategoryErr(ctx, "categories.create", err)
	}
	*category = *created
	return nil
}
