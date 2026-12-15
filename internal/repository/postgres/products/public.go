package products

import (
	"context"
	"errors"

	"e-vendas/internal/domain/products"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ListPublicProductsByStoreSlug e o catalogo publico da loja: loja ativa
// resolvida pelo slug; so produtos ativos de categorias ativas. Traz
// categoria (nome/slug) e dispara o carregamento de imagens/cores/
// tamanhos. Slug inexistente ou loja nao ativa = lista vazia (o front
// trata como loja nao encontrada olhando a loja publica).
func (repo *ProductRepository) ListPublicProductsByStoreSlug(ctx context.Context, slug string, page, perPage int) ([]products.Product, int, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT p.id, p.store_id, p.category_id, c.name, c.slug, p.name,
			COALESCE(p.description, ''), COALESCE(p.sku, ''), p.price_cents,
			p.stock_quantity, p.active, p.created_at, p.updated_at,
			COUNT(*) OVER() AS total
		FROM products p
		JOIN stores s ON s.id = p.store_id AND s.slug = $1 AND s.status = $4
		JOIN categories c ON c.id = p.category_id AND c.active
		WHERE p.active
		ORDER BY p.created_at DESC
		LIMIT $2 OFFSET $3`, slug, perPage, (page-1)*perPage, string(stores.StoreStatusActive))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return []products.Product{}, 0, nil
		}
		return nil, 0, postgres.ErroDB(ctx, "products.public.list", err)
	}
	defer rows.Close()

	out := make([]products.Product, 0)
	total := 0
	for rows.Next() {
		var p products.Product
		var stock pgtype.Int4
		var rowTotal int64
		if err := rows.Scan(&p.ID, &p.StoreID, &p.CategoryID, &p.CategoryName, &p.CategorySlug, &p.Name,
			&p.Description, &p.SKU, &p.PriceCents,
			&stock, &p.Active, &p.CreatedAt, &p.UpdatedAt, &rowTotal); err != nil {
			return nil, 0, postgres.ErroDB(ctx, "products.public.list.scan", err)
		}
		if stock.Valid {
			v := int(stock.Int32)
			p.StockQuantity = &v
		}
		total = int(rowTotal)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, postgres.ErroDB(ctx, "products.public.list.rows", err)
	}
	if err := loadVariationsBatch(ctx, repo.db, out); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}
