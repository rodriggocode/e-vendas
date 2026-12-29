package products

import (
	"context"
	"errors"
	"strings"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/products"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

const productColumns = `id, store_id, category_id, name,
	COALESCE(description, ''), COALESCE(sku, ''), price_cents,
	stock_quantity, active, created_at, updated_at, tem_receita`

type productScanner interface {
	Scan(dest ...any) error
}

// rowQuerier e o minimo comum entre pool e transacao para carregar as
// variacoes dentro ou fora da escrita do produto.
type rowQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func scanProduct(s productScanner) (*products.Product, error) {
	p := &products.Product{}
	var stock pgtype.Int4
	err := s.Scan(&p.ID, &p.StoreID, &p.CategoryID, &p.Name,
		&p.Description, &p.SKU, &p.PriceCents,
		&stock, &p.Active, &p.CreatedAt, &p.UpdatedAt, &p.TemReceita)
	if err != nil {
		return nil, err
	}
	if stock.Valid {
		v := int(stock.Int32)
		p.StockQuantity = &v
	}
	return p, nil
}

// mapProductErr classifica erros de escrita: SKU duplicado vira conflito,
// categoria inexistente/invalida vira erro de validacao.
func mapProductErr(ctx context.Context, op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			return &domain.ValidationError{Message: "categoria nao encontrada"}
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

// loadVariationsBatch carrega imagens/cores/tamanhos de uma lista de
// produtos em 3 consultas (ANY), na ordem de sort_order/position.
func loadVariationsBatch(ctx context.Context, q rowQuerier, items []products.Product) error {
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
		SELECT product_id, url FROM product_images
		WHERE product_id = ANY($1::uuid[]) ORDER BY product_id, position, created_at`, ids)
	if err != nil {
		return postgres.ErroDB(ctx, "products.variations.images", err)
	}
	for rows.Next() {
		var pid, url string
		if err := rows.Scan(&pid, &url); err != nil {
			rows.Close()
			return postgres.ErroDB(ctx, "products.variations.images.scan", err)
		}
		if i, ok := byID[pid]; ok {
			items[i].Images = append(items[i].Images, url)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return postgres.ErroDB(ctx, "products.variations.images.rows", err)
	}
	rows.Close()

	rows, err = q.Query(ctx, `
		SELECT product_id, id, name, hex, COALESCE(image_url, ''), sort_order
		FROM product_colors
		WHERE product_id = ANY($1::uuid[]) ORDER BY product_id, sort_order, created_at`, ids)
	if err != nil {
		return postgres.ErroDB(ctx, "products.variations.colors", err)
	}
	for rows.Next() {
		var pid string
		var c products.ProductColor
		if err := rows.Scan(&pid, &c.ID, &c.Name, &c.Hex, &c.ImageURL, &c.SortOrder); err != nil {
			rows.Close()
			return postgres.ErroDB(ctx, "products.variations.colors.scan", err)
		}
		if i, ok := byID[pid]; ok {
			items[i].Colors = append(items[i].Colors, c)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return postgres.ErroDB(ctx, "products.variations.colors.rows", err)
	}
	rows.Close()

	rows, err = q.Query(ctx, `
		SELECT product_id, size FROM product_sizes
		WHERE product_id = ANY($1::uuid[]) ORDER BY product_id, sort_order, created_at`, ids)
	if err != nil {
		return postgres.ErroDB(ctx, "products.variations.sizes", err)
	}
	for rows.Next() {
		var pid, size string
		if err := rows.Scan(&pid, &size); err != nil {
			rows.Close()
			return postgres.ErroDB(ctx, "products.variations.sizes.scan", err)
		}
		if i, ok := byID[pid]; ok {
			items[i].Sizes = append(items[i].Sizes, size)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return postgres.ErroDB(ctx, "products.variations.sizes.rows", err)
	}
	rows.Close()
	return nil
}

// insertVariations grava imagens/cores/tamanhos do produto dentro da tx.
// Chamadores garantem nao-duplicidade (usecase deduplica).
func insertVariations(ctx context.Context, tx pgx.Tx, storeID, productID string, p *products.Product) error {
	for i, url := range p.Images {
		url = strings.TrimSpace(url)
		if url == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO product_images (product_id, url, position) VALUES ($1::uuid, $2, $3)`,
			productID, url, i); err != nil {
			return postgres.ErroDB(ctx, "products.create.image", err)
		}
	}
	for i, c := range p.Colors {
		if _, err := tx.Exec(ctx, `
			INSERT INTO product_colors (store_id, product_id, name, hex, image_url, sort_order)
			VALUES ($1::uuid, $2::uuid, $3, $4, NULLIF($5, ''), $6)`,
			storeID, productID, strings.TrimSpace(c.Name), strings.TrimSpace(c.Hex), strings.TrimSpace(c.ImageURL), i); err != nil {
			return mapProductErr(ctx, "products.create.color", err)
		}
	}
	for i, size := range p.Sizes {
		size = strings.TrimSpace(size)
		if size == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO product_sizes (store_id, product_id, size, sort_order)
			VALUES ($1::uuid, $2::uuid, $3, $4)`,
			storeID, productID, size, i); err != nil {
			return mapProductErr(ctx, "products.create.size", err)
		}
	}
	return nil
}

func (repo *ProductRepository) CreateProduct(ctx context.Context, storeID string, product *products.Product) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return postgres.ErroDB(ctx, "products.create.begin", err)
	}
	defer tx.Rollback(ctx)

	inImages, inColors, inSizes := product.Images, product.Colors, product.Sizes
	created, err := scanProduct(tx.QueryRow(ctx, `
		INSERT INTO products (store_id, category_id, name, description, sku, price_cents, stock_quantity)
		VALUES ($1::uuid, $2::uuid, $3, NULLIF($4, ''), NULLIF($5, ''), $6, $7)
		RETURNING `+productColumns, storeID, product.CategoryID, product.Name,
		product.Description, product.SKU, product.PriceCents, product.StockQuantity))
	if err != nil {
		return mapProductErr(ctx, "products.create", err)
	}
	*product = *created
	product.Images, product.Colors, product.Sizes = inImages, inColors, inSizes

	if err := insertVariations(ctx, tx, storeID, product.ID, product); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return postgres.ErroDB(ctx, "products.create.commit", err)
	}

	full, err := repo.GetProductByID(ctx, storeID, product.ID)
	if err == nil {
		*product = *full
	}
	return nil
}
