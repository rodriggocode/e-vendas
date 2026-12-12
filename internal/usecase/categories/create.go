package categories

import (
	"context"
	"strings"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/categories"
)

type CategoryUseCase struct {
	repo categories.Repository
}

func NewCategoryUseCase(repo categories.Repository) *CategoryUseCase {
	return &CategoryUseCase{repo: repo}
}

type CreateInput struct {
	Name             string
	ParentCategoryID *string
	SortOrder        int
}

func normalizeParent(parent *string) *string {
	if parent == nil {
		return nil
	}
	if p := strings.TrimSpace(*parent); p != "" {
		return &p
	}
	return nil
}

func (uc *CategoryUseCase) CreateCategory(ctx context.Context, in CreateInput) (*categories.Category, error) {
	name := strings.TrimSpace(in.Name)
	category := &categories.Category{
		ParentCategoryID: normalizeParent(in.ParentCategoryID),
		Name:             name,
		Slug:             slugify(name),
		Active:           true,
		SortOrder:        in.SortOrder,
	}
	if err := validateCategory(category); err != nil {
		return nil, err
	}
	if err := uc.repo.CreateCategory(ctx, category); err != nil {
		return nil, err
	}
	return category, nil
}

func validateCategory(c *categories.Category) error {
	if n := utf8.RuneCountInString(c.Name); n < 2 || n > 120 {
		return &domain.ValidationError{Message: "nome deve ter entre 2 e 120 caracteres"}
	}
	if c.Slug == "" {
		return &domain.ValidationError{Message: "nome invalido para gerar slug"}
	}
	if c.SortOrder < 0 {
		return &domain.ValidationError{Message: "sort_order nao pode ser negativo"}
	}
	return nil
}

// slugify: minusculas, sem acento, separadores viram um hifen so.
func slugify(s string) string {
	var b strings.Builder
	lastHyphen := true
	for _, r := range strings.ToLower(s) {
		r = foldAccent(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastHyphen = false
		} else if !lastHyphen {
			b.WriteByte('-')
			lastHyphen = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func foldAccent(r rune) rune {
	switch r {
	case 'á', 'à', 'â', 'ã', 'ä':
		return 'a'
	case 'é', 'è', 'ê', 'ë':
		return 'e'
	case 'í', 'ì', 'î', 'ï':
		return 'i'
	case 'ó', 'ò', 'ô', 'õ', 'ö':
		return 'o'
	case 'ú', 'ù', 'û', 'ü':
		return 'u'
	case 'ç':
		return 'c'
	case 'ñ':
		return 'n'
	}
	return r
}
