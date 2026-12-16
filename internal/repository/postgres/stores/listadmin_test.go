package stores

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Testes de integracao do ListStoresForAdmin: rodam contra o banco ja
// migrado quando DATABASE_URL esta definida (pulados caso contrario).
// Conferem product_count/order_count da visao admin numa loja propria.

func novaPoolStoresAdmin(t *testing.T) *pgxpool.Pool {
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

func TestListStoresForAdmin_ComContagens(t *testing.T) {
	pool := novaPoolStoresAdmin(t)
	repo := NewStoreRepository(pool)
	ctx := context.Background()
	sufixo := fmt.Sprintf("%d", time.Now().UnixNano())

	var lojaID, categoriaID, produtoID, clienteID, pedidoID string
	mustID := func(rotulo string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", rotulo, err)
		}
	}
	mustID("loja", pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug, accepts_pickup, status, accepted_payment_methods)
		VALUES ('QA ListAdmin', $1, true, 'pending', ARRAY['pix']) RETURNING id::text`,
		"qa-listadmin-"+sufixo).Scan(&lojaID))
	mustID("categoria", pool.QueryRow(ctx, `
		INSERT INTO categories (name, slug) VALUES ('QA ListAdmin', $1) RETURNING id::text`,
		"qa-listadmin-cat-"+sufixo).Scan(&categoriaID))
	mustID("produto", pool.QueryRow(ctx, `
		INSERT INTO products (store_id, category_id, name, price_cents)
		VALUES ($1, $2, 'QA Produto', 1000) RETURNING id::text`,
		lojaID, categoriaID).Scan(&produtoID))
	mustID("cliente", pool.QueryRow(ctx, `
		INSERT INTO customers (name, phone) VALUES ('QA Cliente', $1) RETURNING id::text`,
		"118"+sufixo[:9]).Scan(&clienteID))
	mustID("pedido", pool.QueryRow(ctx, `
		INSERT INTO orders (store_id, customer_id, tracking_code, fulfillment_type,
		                    payment_method, subtotal_cents, total_cents)
		VALUES ($1, $2, $3, 'pickup', 'pix', 1000, 1000) RETURNING id::text`,
		lojaID, clienteID, "qa-listadmin-trk-"+sufixo).Scan(&pedidoID))

	t.Cleanup(func() {
		cctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = pool.Exec(cctx, `DELETE FROM orders WHERE id = $1::uuid`, pedidoID)
		_, _ = pool.Exec(cctx, `DELETE FROM products WHERE id = $1::uuid`, produtoID)
		_, _ = pool.Exec(cctx, `DELETE FROM categories WHERE id = $1::uuid`, categoriaID)
		_, _ = pool.Exec(cctx, `DELETE FROM stores WHERE id = $1::uuid`, lojaID)
		_, _ = pool.Exec(cctx, `DELETE FROM customers WHERE id = $1::uuid`, clienteID)
	})

	lista, err := repo.ListStoresForAdmin(ctx, "pending")
	if err != nil {
		t.Fatalf("ListStoresForAdmin: %v", err)
	}
	var achou bool
	for _, s := range lista {
		if s.ID == lojaID {
			achou = true
			if s.ProductCount != 1 || s.OrderCount != 1 {
				t.Errorf("loja %s: product_count=%d order_count=%d, esperado 1/1",
					lojaID, s.ProductCount, s.OrderCount)
			}
			if s.Name != "QA ListAdmin" {
				t.Errorf("nome = %q, esperado QA ListAdmin (scan descasou)", s.Name)
			}
		}
	}
	if !achou {
		t.Errorf("loja %s nao apareceu na fila pending", lojaID)
	}
}
