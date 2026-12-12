package categories

import (
	"context"
	"errors"
	"strings"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/categories"
)

type UpdateInput struct {
	Name             string
	ParentCategoryID *string
	SortOrder        int
	Active           bool
}

func (uc *CategoryUseCase) UpdateCategory(ctx context.Context, id string, in UpdateInput) (*categories.Category, error) {
	// Garante 404 se a categoria nao existe (e reaproveita a existencia).
	if _, err := uc.repo.GetCategoryByID(ctx, id); err != nil {
		return nil, err
	}

	parent := normalizeParent(in.ParentCategoryID)
	if parent != nil {
		if err := uc.validateParent(ctx, id, *parent); err != nil {
			return nil, err
		}
	}

	name := strings.TrimSpace(in.Name)
	category := &categories.Category{
		ParentCategoryID: parent,
		Name:             name,
		Slug:             slugify(name),
		Active:           in.Active,
		SortOrder:        in.SortOrder,
	}
	if err := validateCategory(category); err != nil {
		return nil, err
	}
	if err := uc.repo.UpdateCategory(ctx, id, category); err != nil {
		return nil, err
	}
	return category, nil
}

// validateParent impede pai = ela mesma e ciclos (categoria virar pai de um
// descendente dela), subindo a cadeia de pais a partir do pai proposto.
func (uc *CategoryUseCase) validateParent(ctx context.Context, id, parentID string) error {
	if parentID == id {
		return &domain.ValidationError{Message: "categoria nao pode ser pai dela mesma"}
	}
	visited := map[string]bool{}
	current := &parentID
	for current != nil {
		if *current == id {
			return &domain.ValidationError{Message: "categoria pai criaria um ciclo"}
		}
		if visited[*current] {
			return &domain.ValidationError{Message: "cadeia de categorias com ciclo"}
		}
		visited[*current] = true
		parent, err := uc.repo.GetCategoryByID(ctx, *current)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return &domain.ValidationError{Message: "categoria pai nao encontrada"}
			}
			return err
		}
		current = parent.ParentCategoryID
	}
	return nil
}
