package products

import (
	"context"
	"strings"

	"e-vendas/internal/domain/products"
)

// ListPublicProductsBySlug e o catalogo publico da loja (sem auth):
// paginacao igual a interna.
func (uc *ProductUseCase) ListPublicProductsBySlug(ctx context.Context, slug string, page, perPage int) ([]products.Product, int, int, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	items, total, err := uc.repo.ListPublicProductsByStoreSlug(ctx, strings.TrimSpace(slug), page, perPage)
	return items, total, page, perPage, err
}
