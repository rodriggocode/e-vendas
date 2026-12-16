package categories

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"e-vendas/internal/domain"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Testes de integracao do DELETE de categoria: rodam contra o banco ja
// migrado quando DATABASE_URL esta definida (pulados caso contrario).
// Inserem linhas proprias (slug unico) e apagam tudo no fim.

func novaPoolCategorias(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL nao definida; pulando teste de integracao")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := postgres.Open(ctx, url)
	if err != nil {
		t.Fatalf("abrindo pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestDeleteCategory_RepoIntegracao(t *testing.T) {
	pool := novaPoolCategorias(t)
	repo := NewCategoryRepository(pool)
	ctx := context.Background()
	sufixo := fmt.Sprintf("%d", time.Now().UnixNano())

	var lojaID, catPai, catFilha, catComProduto, catSolta, produtoID string
	mustID := func(rotulo string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", rotulo, err)
		}
	}
	mustID("loja", pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug, accepts_pickup, status, accepted_payment_methods)
		VALUES ('QA DelCat', $1, true, 'active', ARRAY['pix']) RETURNING id::text`,
		"qa-delcat-loja-"+sufixo).Scan(&lojaID))
	mustID("categoria pai", pool.QueryRow(ctx, `
		INSERT INTO categories (name, slug) VALUES ('QA Pai', $1) RETURNING id::text`,
		"qa-delcat-pai-"+sufixo).Scan(&catPai))
	mustID("categoria filha", pool.QueryRow(ctx, `
		INSERT INTO categories (name, slug, parent_category_id) VALUES ('QA Filha', $1, $2) RETURNING id::text`,
		"qa-delcat-filha-"+sufixo, catPai).Scan(&catFilha))
	mustID("categoria com produto", pool.QueryRow(ctx, `
		INSERT INTO categories (name, slug) VALUES ('QA ComProduto', $1) RETURNING id::text`,
		"qa-delcat-prod-"+sufixo).Scan(&catComProduto))
	mustID("categoria solta", pool.QueryRow(ctx, `
		INSERT INTO categories (name, slug) VALUES ('QA Solta', $1) RETURNING id::text`,
		"qa-delcat-solta-"+sufixo).Scan(&catSolta))
	mustID("produto", pool.QueryRow(ctx, `
		INSERT INTO products (store_id, category_id, name, price_cents)
		VALUES ($1, $2, 'QA Produto', 1000) RETURNING id::text`,
		lojaID, catComProduto).Scan(&produtoID))

	t.Cleanup(func() {
		cctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = pool.Exec(cctx, `DELETE FROM products WHERE id = $1::uuid`, produtoID)
		_, _ = pool.Exec(cctx, `DELETE FROM categories WHERE id IN ($1::uuid, $2::uuid, $3::uuid, $4::uuid)`,
			catPai, catFilha, catComProduto, catSolta)
		_, _ = pool.Exec(cctx, `DELETE FROM stores WHERE id = $1::uuid`, lojaID)
	})

	// Contagens por tipo de referencia.
	prod, sub, err := repo.CountCategoryReferences(ctx, catPai)
	if err != nil || prod != 0 || sub != 1 {
		t.Errorf("pai: products=%d sub=%d err=%v, esperado 0/1/nil", prod, sub, err)
	}
	prod, sub, err = repo.CountCategoryReferences(ctx, catComProduto)
	if err != nil || prod != 1 || sub != 0 {
		t.Errorf("com produto: products=%d sub=%d err=%v, esperado 1/0/nil", prod, sub, err)
	}

	// DELETE com produto esbarra no FK RESTRICT -> conflito (rede de
	// seguranca alem da contagem do usecase).
	if err := repo.DeleteCategory(ctx, catComProduto); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("delete com produto: err = %v, esperado ErrConflict", err)
	}

	// DELETE de categoria solta apaga; depois, nao encontrada.
	if err := repo.DeleteCategory(ctx, catSolta); err != nil {
		t.Fatalf("delete solta: %v", err)
	}
	if _, err := repo.GetCategoryByID(ctx, catSolta); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("get apos delete: err = %v, esperado ErrNotFound", err)
	}

	// UUID valido inexistente -> nao encontrada; UUID invalido -> validacao.
	if err := repo.DeleteCategory(ctx, "00000000-0000-0000-0000-000000000001"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("delete inexistente: err = %v, esperado ErrNotFound", err)
	}
	var vErr *domain.ValidationError
	if err := repo.DeleteCategory(ctx, "invalido"); !errors.As(err, &vErr) {
		t.Errorf("delete id invalido: err = %v, esperado ValidationError", err)
	}
}
