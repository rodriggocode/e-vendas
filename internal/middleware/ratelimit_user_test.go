package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"e-vendas/internal/security"
)

// Testes do RateLimitUser (limite por usuário autenticado, commit 70965e5),
// aplicado em PUT e DELETE /api/v1/users/me com a cota de e-mail da config
// (5/min, burst 3 por padrão). Cobre: 429 após o burst, isolamento entre
// usuários, ordem depois do Authentication e balde compartilhado pelo escopo.

var qaUserSecret = []byte("0123456789abcdef0123456789abcdef")

type qaActiveChecker struct {
	active bool
	err    error
}

func (c qaActiveChecker) IsActive(ctx context.Context, id int) (bool, error) {
	return c.active, c.err
}

func qaUserToken(t *testing.T, id int) string {
	t.Helper()
	tok, err := security.GenerationToken(id, qaUserSecret)
	if err != nil {
		t.Fatalf("gerando token: %v", err)
	}
	return tok
}

func qaUserHandler(status int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := UserIDFromContext(r.Context())
		w.Header().Set("X-User-ID", strconv.Itoa(id))
		w.WriteHeader(status)
	}
}

// muxComRateLimitUser monta Authentication -> RateLimitUser(scope) -> handler.
func muxComRateLimitUser(perMin, burst int, scope string, rotas ...string) http.Handler {
	rl := RateLimitUser(perMin, burst, scope)
	auth := Authentication(qaUserSecret, qaActiveChecker{active: true})

	mux := http.NewServeMux()
	for _, rota := range rotas {
		mux.HandleFunc(rota, auth(rl(qaUserHandler(http.StatusOK))))
	}
	return mux
}

func qaUserReq(t *testing.T, h http.Handler, method, path string, id int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	if id != 0 {
		req.Header.Set("Authorization", "Bearer "+qaUserToken(t, id))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func qaAssertRateLimited(t *testing.T, w *httptest.ResponseRecorder, perMin int) {
	t.Helper()
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, esperado 429; corpo: %s", w.Code, w.Body.String())
	}
	retry := w.Header().Get("Retry-After")
	if retry == "" {
		t.Fatal("429 sem header Retry-After")
	}
	segundos, err := strconv.Atoi(retry)
	if err != nil {
		t.Fatalf("Retry-After = %q, esperado número de segundos", retry)
	}
	esperado := 60 / perMin
	if segundos < 1 || segundos > esperado+1 {
		t.Errorf("Retry-After = %ds, esperado entre 1 e %ds", segundos, esperado+1)
	}
	var corpo map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &corpo); err != nil {
		t.Fatalf("corpo não é JSON: %s", w.Body.String())
	}
	errObj, ok := corpo["error"].(map[string]any)
	if !ok || errObj["code"] != "rate_limited" {
		t.Errorf("envelope = %s; esperado error.code = rate_limited", w.Body.String())
	}
}

// Burst 3: as três primeiras passam, a quarta leva 429 e a cota não renova na hora.
func TestRateLimitUser_EstouraBurstERetorna429(t *testing.T) {
	h := muxComRateLimitUser(5, 3, "password", "PUT /api/v1/users/me")

	for i := 1; i <= 3; i++ {
		if w := qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 7); w.Code != http.StatusOK {
			t.Fatalf("requisição %d: status = %d, esperado 200; corpo: %s", i, w.Code, w.Body.String())
		}
	}
	qaAssertRateLimited(t, qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 7), 5)
	qaAssertRateLimited(t, qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 7), 5)
}

// O balde é por usuário: o 429 de um não pode derrubar o outro.
func TestRateLimitUser_UsuariosIndependentes(t *testing.T) {
	h := muxComRateLimitUser(5, 3, "password", "PUT /api/v1/users/me")

	for i := 0; i < 3; i++ {
		if w := qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 7); w.Code != http.StatusOK {
			t.Fatalf("usuário 7 requisição %d: status = %d", i+1, w.Code)
		}
	}
	qaAssertRateLimited(t, qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 7), 5)

	w := qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 8)
	if w.Code != http.StatusOK {
		t.Fatalf("usuário 8: status = %d, esperado 200 (baldes colapsando); corpo: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-User-ID"); got != "8" {
		t.Errorf("handler recebeu X-User-ID=%q, esperado 8", got)
	}
}

// Ordem: Authentication roda antes. Sem token (ou token inválido) é 401 e não
// pode consumir a cota do usuário.
func TestRateLimitUser_SemToken401NaoConsomeCota(t *testing.T) {
	h := muxComRateLimitUser(5, 2, "password", "DELETE /api/v1/users/me")

	for i := 0; i < 10; i++ {
		if w := qaUserReq(t, h, http.MethodDelete, "/api/v1/users/me", 0); w.Code != http.StatusUnauthorized {
			t.Fatalf("sem token, requisição %d: status = %d, esperado 401", i+1, w.Code)
		}
	}

	for i := 1; i <= 2; i++ {
		if w := qaUserReq(t, h, http.MethodDelete, "/api/v1/users/me", 7); w.Code != http.StatusOK {
			t.Fatalf("autenticado após 401s, requisição %d: status = %d, esperado 200 (a cota foi consumida sem usuário); corpo: %s",
				i, w.Code, w.Body.String())
		}
	}
	qaAssertRateLimited(t, qaUserReq(t, h, http.MethodDelete, "/api/v1/users/me", 7), 5)
}

// Se o RateLimitUser rodar sem o Authentication (ordem errada), não há usuário
// no contexto: 401 em vez de panic ou de agrupar todo mundo no mesmo balde.
func TestRateLimitUser_SemAuthenticationNoContexto401(t *testing.T) {
	h := RateLimitUser(5, 3, "password")(qaUserHandler(http.StatusOK))

	w := qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 7)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401 (sem usuário no contexto); corpo: %s", w.Code, w.Body.String())
	}
}

// Como no router, PUT e DELETE compartilham o escopo "password": a cota é do
// usuário, não de cada rota isolada.
func TestRateLimitUser_EscopoCompartilhadoEntrePutEDelete(t *testing.T) {
	h := muxComRateLimitUser(5, 3, "password",
		"PUT /api/v1/users/me", "DELETE /api/v1/users/me")

	if w := qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 7); w.Code != http.StatusOK {
		t.Fatalf("PUT 1: status = %d", w.Code)
	}
	if w := qaUserReq(t, h, http.MethodDelete, "/api/v1/users/me", 7); w.Code != http.StatusOK {
		t.Fatalf("DELETE 1: status = %d", w.Code)
	}
	if w := qaUserReq(t, h, http.MethodPut, "/api/v1/users/me", 7); w.Code != http.StatusOK {
		t.Fatalf("PUT 2: status = %d", w.Code)
	}
	qaAssertRateLimited(t, qaUserReq(t, h, http.MethodDelete, "/api/v1/users/me", 7), 5)
}

// Escopos diferentes têm baldes diferentes (ex.: "password" x "update-profile").
func TestRateLimitUser_EscoposDiferentesSaoIndependentes(t *testing.T) {
	senha := muxComRateLimitUser(5, 1, "password", "PUT /api/v1/users/me")
	perfil := muxComRateLimitUser(5, 1, "update-profile", "PUT /api/v1/users/me")

	if w := qaUserReq(t, senha, http.MethodPut, "/api/v1/users/me", 7); w.Code != http.StatusOK {
		t.Fatalf("escopo password: status = %d", w.Code)
	}
	qaAssertRateLimited(t, qaUserReq(t, senha, http.MethodPut, "/api/v1/users/me", 7), 5)

	if w := qaUserReq(t, perfil, http.MethodPut, "/api/v1/users/me", 7); w.Code != http.StatusOK {
		t.Fatalf("escopo update-profile: status = %d, esperado 200 (baldes de escopos diferentes)", w.Code)
	}
}
