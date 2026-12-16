package admin

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Testes de integracao do GetOverview: rodam contra o banco ja migrado
// quando DATABASE_URL esta definida (pulados caso contrario). Inserem
// linhas proprias com slug/email/tracking unicos e apagam tudo no fim;
// a assercao e por DIFERENCA de contadores (antes/depois), porque o banco
// de dev ja tem dados. Rodar isolado (go test -p 1 ...): outro pacote de
// integracao inserindo loja/categoria em paralelo polui o delta.

func novaPoolAdmin(t *testing.T) *pgxpool.Pool {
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

func TestGetOverview_ContaPorDelta(t *testing.T) {
	pool := novaPoolAdmin(t)
	repo := NewAdminRepository(pool)
	ctx := context.Background()
	sufixo := fmt.Sprintf("%d", time.Now().UnixNano())

	antes, err := repo.GetOverview(ctx)
	if err != nil {
		t.Fatalf("overview (antes): %v", err)
	}

	var userID int
	var storePend, storeAtiva, storeSusp, catAtiva, catInativa, produtoID, clienteID, pedidoID string
	mustID := func(rotulo string, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("%s: %v", rotulo, err)
		}
	}
	mustID("user", pool.QueryRow(ctx, `
		INSERT INTO users (name, email, password_hash)
		VALUES ('QA Overview', $1, 'hash-fake') RETURNING id`,
		"qa-overview-"+sufixo+"@example.com").Scan(&userID))
	mustID("loja pending", pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug, accepts_pickup, status, accepted_payment_methods)
		VALUES ('QA Pend', $1, true, 'pending', ARRAY['pix']) RETURNING id::text`,
		"qa-ov-pend-"+sufixo).Scan(&storePend))
	mustID("loja active", pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug, accepts_pickup, status, accepted_payment_methods)
		VALUES ('QA Ativa', $1, true, 'active', ARRAY['pix']) RETURNING id::text`,
		"qa-ov-ativa-"+sufixo).Scan(&storeAtiva))
	mustID("loja suspended", pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug, accepts_pickup, status, accepted_payment_methods)
		VALUES ('QA Susp', $1, true, 'suspended', ARRAY['pix']) RETURNING id::text`,
		"qa-ov-susp-"+sufixo).Scan(&storeSusp))
	mustID("categoria ativa", pool.QueryRow(ctx, `
		INSERT INTO categories (name, slug, active) VALUES ('QA Ativa', $1, true) RETURNING id::text`,
		"qa-ov-cat-ativa-"+sufixo).Scan(&catAtiva))
	mustID("categoria inativa", pool.QueryRow(ctx, `
		INSERT INTO categories (name, slug, active) VALUES ('QA Inativa', $1, false) RETURNING id::text`,
		"qa-ov-cat-inativa-"+sufixo).Scan(&catInativa))
	mustID("produto", pool.QueryRow(ctx, `
		INSERT INTO products (store_id, category_id, name, price_cents)
		VALUES ($1, $2, 'QA Produto', 1000) RETURNING id::text`,
		storeAtiva, catAtiva).Scan(&produtoID))
	mustID("cliente", pool.QueryRow(ctx, `
		INSERT INTO customers (name, phone) VALUES ('QA Cliente', $1) RETURNING id::text`,
		"119"+sufixo[:9]).Scan(&clienteID))
	mustID("pedido", pool.QueryRow(ctx, `
		INSERT INTO orders (store_id, customer_id, tracking_code, fulfillment_type,
		                    payment_method, subtotal_cents, total_cents)
		VALUES ($1, $2, $3, 'pickup', 'pix', 1000, 1000) RETURNING id::text`,
		storeAtiva, clienteID, "qa-ov-track-"+sufixo).Scan(&pedidoID))

	t.Cleanup(func() {
		cctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = pool.Exec(cctx, `DELETE FROM orders WHERE id = $1::uuid`, pedidoID)
		_, _ = pool.Exec(cctx, `DELETE FROM products WHERE id = $1::uuid`, produtoID)
		_, _ = pool.Exec(cctx, `DELETE FROM categories WHERE id IN ($1::uuid, $2::uuid)`, catAtiva, catInativa)
		_, _ = pool.Exec(cctx, `DELETE FROM stores WHERE id IN ($1::uuid, $2::uuid, $3::uuid)`, storePend, storeAtiva, storeSusp)
		_, _ = pool.Exec(cctx, `DELETE FROM customers WHERE id = $1::uuid`, clienteID)
		_, _ = pool.Exec(cctx, `DELETE FROM users WHERE id = $1`, userID)
	})

	depois, err := repo.GetOverview(ctx)
	if err != nil {
		t.Fatalf("overview (depois): %v", err)
	}

	delta := func(antesN, depoisN int64) int64 { return depoisN - antesN }
	if delta(antes.Stores.Pending, depois.Stores.Pending) != 1 {
		t.Errorf("stores.pending delta = %d, esperado 1", delta(antes.Stores.Pending, depois.Stores.Pending))
	}
	if delta(antes.Stores.Active, depois.Stores.Active) != 1 {
		t.Errorf("stores.active delta = %d, esperado 1", delta(antes.Stores.Active, depois.Stores.Active))
	}
	if delta(antes.Stores.Suspended, depois.Stores.Suspended) != 1 {
		t.Errorf("stores.suspended delta = %d, esperado 1", delta(antes.Stores.Suspended, depois.Stores.Suspended))
	}
	if delta(antes.Stores.Total, depois.Stores.Total) != 3 {
		t.Errorf("stores.total delta = %d, esperado 3", delta(antes.Stores.Total, depois.Stores.Total))
	}
	if delta(antes.Categories.Active, depois.Categories.Active) != 1 {
		t.Errorf("categories.active delta = %d, esperado 1", delta(antes.Categories.Active, depois.Categories.Active))
	}
	if delta(antes.Categories.Total, depois.Categories.Total) != 2 {
		t.Errorf("categories.total delta = %d, esperado 2", delta(antes.Categories.Total, depois.Categories.Total))
	}
	if delta(antes.Products.Total, depois.Products.Total) != 1 {
		t.Errorf("products.total delta = %d, esperado 1", delta(antes.Products.Total, depois.Products.Total))
	}
	if delta(antes.Orders.Total, depois.Orders.Total) != 1 {
		t.Errorf("orders.total delta = %d, esperado 1", delta(antes.Orders.Total, depois.Orders.Total))
	}
	if delta(antes.Users.Total, depois.Users.Total) != 1 {
		t.Errorf("users.total delta = %d, esperado 1", delta(antes.Users.Total, depois.Users.Total))
	}
}
