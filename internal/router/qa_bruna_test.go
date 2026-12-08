package router

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Testes de integracao da Bruna (QA) contra PostgreSQL real.
// Requer DATABASE_URL e SECRET_KEY (>=32) no ambiente; sem isso, pula.

func qaAmbiente(t *testing.T) (http.Handler, *pgxpool.Pool) {
	t.Helper()
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL nao definida; pulando teste QA com banco")
	}
	if len(os.Getenv("SECRET_KEY")) < 32 {
		t.Skip("SECRET_KEY ausente/curta para os testes QA com banco")
	}
	return novoAmbienteDeFiacao(t)
}

func qaRegistrar(t *testing.T, h http.Handler, prefixo string) string {
	t.Helper()
	email := emailDeFiacao(t, prefixo)
	t.Cleanup(func() {})
	corpo := corpoJSON(t, map[string]any{
		"name": "QA Bruna", "email": email, "phone": "(11) 99999-8888", "password": "senha12345",
	})
	w := enviarRegistro(t, h, "application/json", corpo)
	if w.Code != http.StatusCreated {
		t.Fatalf("setup register: status=%d esperado 201 corpo=%s", w.Code, w.Body.String())
	}
	return email
}

func qaLogin(t *testing.T, h http.Handler, email, senha string) (int, string) {
	t.Helper()
	corpo := corpoJSON(t, map[string]any{"email": email, "password": senha})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/login", bytes.NewReader(corpo))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w.Code, w.Body.String()
}

func qaTokenDe(t *testing.T, h http.Handler, email string) string {
	t.Helper()
	code, body := qaLogin(t, h, email, "senha12345")
	if code != http.StatusOK {
		t.Fatalf("setup login: status=%d esperado 200 corpo=%s", code, body)
	}
	var resp struct {
		Token string `json:"token_jwt"`
	}
	if err := json.Unmarshal([]byte(body), &resp); err != nil || resp.Token == "" {
		t.Fatalf("setup login sem token_jwt: corpo=%s err=%v", body, err)
	}
	return resp.Token
}

func qaReq(t *testing.T, h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewReader([]byte(body)))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func qaAtivo(t *testing.T, pool *pgxpool.Pool, email string) bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var ativo bool
	if err := pool.QueryRow(ctx, "SELECT active FROM users WHERE email=$1", email).Scan(&ativo); err != nil {
		t.Fatalf("lendo active de %s: %v", email, err)
	}
	return ativo
}

func qaIDPorEmail(t *testing.T, pool *pgxpool.Pool, email string) int {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var id int
	if err := pool.QueryRow(ctx, "SELECT id FROM users WHERE email=$1", email).Scan(&id); err != nil {
		t.Fatalf("lendo id de %s: %v", email, err)
	}
	return id
}

// DeleteUser anonimiza o e-mail (excluido+<id>@invalid); o soft-delete e
// conferido pelo id e a limpeza tambem precisa ser por id.
func qaAtivoPorID(t *testing.T, pool *pgxpool.Pool, id int) bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var ativo bool
	if err := pool.QueryRow(ctx, "SELECT active FROM users WHERE id=$1", id).Scan(&ativo); err != nil {
		t.Fatalf("lendo active do id %d: %v", id, err)
	}
	return ativo
}

func qaLimparUsuarioPorID(t *testing.T, pool *pgxpool.Pool, id int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id=$1", id); err != nil {
		t.Logf("limpeza do id %d: %v", id, err)
	}
}

func TestQA_Banco_DeleteMeFluxoCompleto(t *testing.T) {
	h, pool := qaAmbiente(t)
	email := qaRegistrar(t, h, "qa.delete")
	t.Cleanup(func() { limparUsuarioDeFiacao(t, pool, email) })
	token := qaTokenDe(t, h, email)
	id := qaIDPorEmail(t, pool, email)
	t.Cleanup(func() { qaLimparUsuarioPorID(t, pool, id) })

	// Contrato de b9ed195: DELETE /me exige a senha no corpo.
	if w := qaReq(t, h, http.MethodDelete, "/api/v1/users/me", token, `{"password":"senha12345"}`); w.Code != http.StatusNoContent {
		t.Fatalf("DELETE /me valido: status=%d esperado 204 corpo=%s", w.Code, w.Body.String())
	}
	if qaAtivoPorID(t, pool, id) {
		t.Errorf("apos DELETE, active deveria ser false no banco")
	}
	if code, body := qaLogin(t, h, email, "senha12345"); code != http.StatusUnauthorized {
		t.Errorf("login apos delete: status=%d esperado 401 corpo=%s", code, body)
	}
	// Depois do soft-delete o Authentication barra o token (IsActive=false):
	// as rotas protegidas respondem 401 antes de chegar ao handler.
	if w := qaReq(t, h, http.MethodPut, "/api/v1/users/me", token, `{"name":"QA Bruna","email":"`+email+`","phone":"11999998888"}`); w.Code != http.StatusUnauthorized {
		t.Errorf("PUT /me com token de usuario deletado: status=%d esperado 401 (token invalidado pelo soft-delete) corpo=%s", w.Code, w.Body.String())
	}
	if w := qaReq(t, h, http.MethodDelete, "/api/v1/users/me", token, `{"password":"senha12345"}`); w.Code != http.StatusUnauthorized {
		t.Errorf("segundo DELETE /me: status=%d esperado 401 (token invalidado pelo soft-delete), obtido corpo=%s", w.Code, w.Body.String())
	}
}

// DELETE /me com senha errada (403) nao pode inativar a conta.
func TestQA_Banco_DeleteMeSenhaErrada403(t *testing.T) {
	h, pool := qaAmbiente(t)
	email := qaRegistrar(t, h, "qa.delete.senha")
	t.Cleanup(func() { limparUsuarioDeFiacao(t, pool, email) })
	token := qaTokenDe(t, h, email)

	w := qaReq(t, h, http.MethodDelete, "/api/v1/users/me", token, `{"password":"senha-errada"}`)
	if w.Code != http.StatusForbidden {
		t.Fatalf("DELETE senha errada: status=%d esperado 403 corpo=%s", w.Code, w.Body.String())
	}
	if !qaAtivo(t, pool, email) {
		t.Errorf("senha errada inativou a conta no banco")
	}
	if code, body := qaLogin(t, h, email, "senha12345"); code != http.StatusOK {
		t.Errorf("login apos tentativa com senha errada: status=%d esperado 200 corpo=%s", code, body)
	}
}

func TestQA_Banco_SemTokenRotasProtegidas401(t *testing.T) {
	h, _ := qaAmbiente(t)
	casos := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/users"},
		{http.MethodPut, "/api/v1/users/me"},
		{http.MethodDelete, "/api/v1/users/me"},
	}
	for _, c := range casos {
		w := qaReq(t, h, c.method, c.path, "", "")
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%s %s sem token: status=%d esperado 401 corpo=%s", c.method, c.path, w.Code, w.Body.String())
		}
	}
}

func TestQA_Banco_GetUsersAdminENaoAdmin(t *testing.T) {
	h, pool := qaAmbiente(t)
	email := qaRegistrar(t, h, "qa.admin")
	t.Cleanup(func() { limparUsuarioDeFiacao(t, pool, email) })
	token := qaTokenDe(t, h, email)
	if w := qaReq(t, h, http.MethodGet, "/api/v1/users", token, ""); w.Code != http.StatusForbidden {
		t.Errorf("GET /users nao-admin: status=%d esperado 403 corpo=%s", w.Code, w.Body.String())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, "UPDATE users SET is_platform_admin=true WHERE email=$1", email); err != nil {
		t.Fatalf("promovendo admin de teste: %v", err)
	}
	w := qaReq(t, h, http.MethodGet, "/api/v1/users", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /users admin: status=%d esperado 200 corpo=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), email) {
		t.Errorf("GET /users admin nao listou o proprio email; corpo=%s", w.Body.String())
	}
}

func TestQA_Banco_CORSPreflightIncluiPutEDelete(t *testing.T) {
	h, _ := qaAmbiente(t)
	if !strings.Contains(os.Getenv("CORS_ORIGINS"), "http://localhost:8080") {
		t.Skip("CORS_ORIGINS sem http://localhost:8080; pulando teste CORS")
	}
	for _, metodo := range []string{http.MethodPut, http.MethodDelete} {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/users/me", nil)
		req.Header.Set("Origin", "http://localhost:8080")
		req.Header.Set("Access-Control-Request-Method", metodo)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		allow := w.Header().Get("Access-Control-Allow-Methods")
		if !strings.Contains(allow, metodo) {
			t.Errorf("preflight %s: Access-Control-Allow-Methods=%q nao contem %s (navegador bloqueia a chamada)", metodo, allow, metodo)
		}
	}
}

func TestQA_Banco_LoginSenhaErrada401(t *testing.T) {
	h, pool := qaAmbiente(t)
	email := qaRegistrar(t, h, "qa.senha")
	t.Cleanup(func() { limparUsuarioDeFiacao(t, pool, email) })
	if code, body := qaLogin(t, h, email, "senha-errada-123"); code != http.StatusUnauthorized {
		t.Errorf("login senha errada: status=%d esperado 401 corpo=%s", code, body)
	}
}

// Soft-delete: deletar e ocultar, NAO excluir a linha do banco.
// O usuario inativo (active=false) nao pode aparecer na lista de admin,
// mas o registro continua existindo em users com active=false.
func TestQA_Banco_GetUsersAdminOcultaInativoMasMantemRegistro(t *testing.T) {
	h, pool := qaAmbiente(t)
	adminEmail := qaRegistrar(t, h, "qa.adminlista")
	t.Cleanup(func() { limparUsuarioDeFiacao(t, pool, adminEmail) })
	alvoEmail := qaRegistrar(t, h, "qa.adminlista.alvo")
	t.Cleanup(func() { limparUsuarioDeFiacao(t, pool, alvoEmail) })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, "UPDATE users SET is_platform_admin=true WHERE email=$1", adminEmail); err != nil {
		t.Fatalf("promovendo admin de teste: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE users SET active=false WHERE email=$1", alvoEmail); err != nil {
		t.Fatalf("inativando usuario alvo: %v", err)
	}

	token := qaTokenDe(t, h, adminEmail)
	w := qaReq(t, h, http.MethodGet, "/api/v1/users", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /users admin: status=%d esperado 200 corpo=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), adminEmail) {
		t.Errorf("GET /users admin nao listou o admin ativo; corpo=%s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), alvoEmail) {
		t.Errorf("usuario inativo (deletado) apareceu na lista de admin; esperado ocultado (soft-delete, sem excluir do banco); corpo=%s", w.Body.String())
	}

	// Ocultar nao e excluir: a linha continua la, com active=false.
	var ativo bool
	if err := pool.QueryRow(ctx, "SELECT active FROM users WHERE email=$1", alvoEmail).Scan(&ativo); err != nil {
		t.Fatalf("registro do usuario deletado sumiu do banco: %v (esperado manter a linha, active=false)", err)
	}
	if ativo {
		t.Errorf("active do usuario deletado = true, esperado false")
	}
}
