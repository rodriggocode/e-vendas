package router

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"e-vendas/internal/middleware"
	"e-vendas/internal/repository/postgres"
	"e-vendas/internal/security"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DEV-30 (integração HTTP): com Authentication + RequireStoreMember reais,
// o dono acessa o recurso da própria loja e outro usuário autenticado
// recebe 403. As rotas de loja ainda não existem no Router — este teste
// monta a cadeia do mesmo jeito que elas vão compor (DEV-32+).

func qaCriarUsuarioLoja(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var id int
	err := pool.QueryRow(ctx,
		"INSERT INTO users (name, email, password_hash) VALUES ($1, $2, 'x') RETURNING id",
		"QA Loja", emailDeFiacao(t, "qa.store")).Scan(&id)
	if err != nil {
		t.Fatalf("criando usuário de teste da loja: %v", err)
	}
	t.Cleanup(func() { qaLimparUsuarioPorID(t, pool, id) })
	return id
}

func qaTokenDoID(t *testing.T, id int) string {
	t.Helper()

	token, err := security.GenerationToken(id, []byte(os.Getenv("SECRET_KEY")))
	if err != nil {
		t.Fatalf("gerando token do usuário %d: %v", id, err)
	}
	return token
}

func TestQA_Banco_RequireStoreMemberDonoPassaOutro403(t *testing.T) {
	_, pool := qaAmbiente(t)

	userRepo := postgres.NewUserRepository(pool)
	storeRepo := postgres.NewStoreRepository(pool)
	auth := middleware.Authentication([]byte(os.Getenv("SECRET_KEY")), userRepo)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/stores/{store_id}/produtos",
		auth(middleware.RequireStoreMember(storeRepo)(func(w http.ResponseWriter, r *http.Request) {
			storeID, _ := middleware.StoreIDFromContext(r.Context())
			role, _ := middleware.StoreRoleFromContext(r.Context())
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"store_id": storeID, "role": role, "recurso": "produtos"})
		})))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	donoID := qaCriarUsuarioLoja(t, pool)
	outroID := qaCriarUsuarioLoja(t, pool)

	slug := fmt.Sprintf("qa-store-%d", time.Now().UnixNano())
	var storeID string
	err := pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug, accepts_pickup, status, accepted_payment_methods)
		VALUES ($1, $2, true, 'active', ARRAY['pix']) RETURNING id`, "QA Loja DEV30", slug).Scan(&storeID)
	if err != nil {
		t.Fatalf("criando loja de teste: %v", err)
	}
	t.Cleanup(func() {
		cctx, ccancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer ccancel()
		if _, err := pool.Exec(cctx, "DELETE FROM stores WHERE id = $1", storeID); err != nil {
			t.Logf("limpeza da loja: %v", err)
		}
	})

	if _, err := pool.Exec(ctx,
		"INSERT INTO store_users (store_id, user_id, role) VALUES ($1, $2, 'owner')",
		storeID, donoID); err != nil {
		t.Fatalf("vinculando dono à loja: %v", err)
	}

	path := "/api/v1/stores/" + storeID + "/produtos"

	// Dono: passa e o handler enxerga loja/papel do contexto.
	w := qaReq(t, mux, http.MethodGet, path, qaTokenDoID(t, donoID), "")
	if w.Code != http.StatusOK {
		t.Fatalf("dono na própria loja: status=%d esperado 200 corpo=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), storeID) || !strings.Contains(w.Body.String(), `"owner"`) {
		t.Errorf("resposta do dono sem store_id/role do contexto: %s", w.Body.String())
	}

	// Outro usuário autenticado: 403, sem chegar ao handler do recurso.
	w = qaReq(t, mux, http.MethodGet, path, qaTokenDoID(t, outroID), "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("não-membro na loja alheia: status=%d esperado 403 corpo=%s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "produtos") && strings.Contains(w.Body.String(), `"role"`) {
		t.Errorf("não-membro recebeu o recurso da loja: %s", w.Body.String())
	}

	// Loja inexistente: 404.
	w = qaReq(t, mux, http.MethodGet, "/api/v1/stores/00000000-0000-4000-8000-000000000001/produtos", qaTokenDoID(t, donoID), "")
	if w.Code != http.StatusNotFound {
		t.Errorf("loja inexistente: status=%d esperado 404 corpo=%s", w.Code, w.Body.String())
	}

	// Sem token: 401 antes de qualquer check de loja.
	w = qaReq(t, mux, http.MethodGet, path, "", "")
	if w.Code != http.StatusUnauthorized {
		t.Errorf("sem token: status=%d esperado 401 corpo=%s", w.Code, w.Body.String())
	}
}
