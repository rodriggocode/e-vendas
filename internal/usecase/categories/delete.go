package categories

import (
	"context"

	"e-vendas/internal/domain/categories"
)

// DeleteCategory apaga a categoria (admin). Regra do 409: com produtos
// (products.category_id) ou com subcategorias ela nao apaga — o admin
// move/apaga os filhos primeiro (ou desativa a categoria). Sem filhos,
// apaga de vez.
func (uc *CategoryUseCase) DeleteCategory(ctx context.Context, id string) error {
	// Garante 404 (e valida o UUID) antes de contar referencias.
	if _, err := uc.repo.GetCategoryByID(ctx, id); err != nil {
		return err
	}
	products, subcategories, err := uc.repo.CountCategoryReferences(ctx, id)
	if err != nil {
		return err
	}
	if products > 0 {
		return categories.ErrCategoryHasProducts
	}
	if subcategories > 0 {
		return categories.ErrCategoryHasSubcategories
	}
	return uc.repo.DeleteCategory(ctx, id)
}
