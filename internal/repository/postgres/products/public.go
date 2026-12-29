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
			p.stock_quantity, p.active, p.created_at, p.updated_at, p.tem_receita,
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
			&stock, &p.Active, &p.CreatedAt, &p.UpdatedAt, &p.TemReceita, &rowTotal); err != nil {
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
	if err := loadPublicExtrasBatch(ctx, repo.db, out); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

// loadPublicExtrasBatch carrega os adicionais ATIVOS (product_extras)
// de uma pagina de produtos em 1 consulta (ANY), na ordem de
// sort_order: e o que o modal do cliente exibe para montar o pedido.
func loadPublicExtrasBatch(ctx context.Context, q rowQuerier, items []products.Product) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]string, len(items))
	byID := make(map[string]int, len(items))
	for i := range items {
		ids[i] = items[i].ID
		byID[items[i].ID] = i
	}

	rows, err := q.Query(ctx, `
		SELECT product_id, id, name, price_cents, sort_order
		FROM product_extras
		WHERE product_id = ANY($1::uuid[]) AND active
		ORDER BY product_id, sort_order ASC, created_at ASC`, ids)
	if err != nil {
		return postgres.ErroDB(ctx, "products.public.extras", err)
	}
	defer rows.Close()
	for rows.Next() {
		var pid string
		var e products.ProductExtra
		if err := rows.Scan(&pid, &e.ID, &e.Name, &e.PriceCents, &e.SortOrder); err != nil {
			return postgres.ErroDB(ctx, "products.public.extras.scan", err)
		}
		if i, ok := byID[pid]; ok {
			items[i].Extras = append(items[i].Extras, e)
		}
	}
	if err := rows.Err(); err != nil {
		return postgres.ErroDB(ctx, "products.public.extras.rows", err)
	}
	return nil
}
