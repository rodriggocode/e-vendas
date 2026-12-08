package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"e-vendas/internal/config"
)

// configDeTeste usa cota alta: estes testes não exercitam o rate limit.
func configDeTeste() *config.Config {
	return &config.Config{
		RateLimitIPPerMin:    1000000,
		RateLimitIPBurst:     1000000,
		RateLimitEmailPerMin: 1000000,
		RateLimitEmailBurst:  1000000,
	}
}

// Router(nil, ...) é seguro aqui: estas rotas não encostam no banco.
func TestRouter_RaizNaoExisteRetorna404(t *testing.T) {
	w := httptest.NewRecorder()
	Router(nil, configDeTeste()).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, esperado 404; corpo: %s", w.Code, w.Body.String())
	}
}

// Regressão: ARQUITETURA.md P0 — /healthz deve existir.
func TestRouter_HealthzRetorna200JSON(t *testing.T) {
	w := httptest.NewRecorder()
	Router(nil, configDeTeste()).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200; corpo: %s", w.Code, w.Body.String())
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, esperado application/json; corpo: %s", ct, w.Body.String())
	}
}

func TestRouter_RotaDesconhecidaRetorna404(t *testing.T) {
	w := httptest.NewRecorder()
	Router(nil, configDeTeste()).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/rota/qualquer", nil))

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, esperado 404; corpo: %s", w.Code, w.Body.String())
	}
}

// DEV-24: toda resposta carrega X-Request-ID — o enviado, se válido,
// ou um gerado pelo servidor.
func TestRouter_TodaRespostaTemRequestID(t *testing.T) {
	h := Router(nil, configDeTeste())

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set("X-Request-ID", "req-do-cliente-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if got := w.Header().Get("X-Request-ID"); got != "req-do-cliente-1" {
		t.Errorf("X-Request-ID = %q, esperado o do cliente", got)
	}

	for _, path := range []string{"/healthz", "/rota/que-nao-existe"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Header().Get("X-Request-ID") == "" {
			t.Errorf("%s sem X-Request-ID na resposta", path)
		}
	}
}

func TestRouter_MetodoNaoPermitidoRetorna405(t *testing.T) {
	w := httptest.NewRecorder()
	Router(nil, configDeTeste()).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/auth/register", nil))

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, esperado 405; corpo: %s", w.Code, w.Body.String())
	}
}
