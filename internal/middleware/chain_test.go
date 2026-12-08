package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// capturarSlogJSON troca o slog.Default() por um handler JSON em buffer.
func capturarSlogJSON(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })

	return &buf
}

func ultimoLogJSON(t *testing.T, buf *bytes.Buffer, msg string) map[string]any {
	t.Helper()

	var achado map[string]any
	for _, linha := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if linha == "" {
			continue
		}
		var registro map[string]any
		if err := json.Unmarshal([]byte(linha), &registro); err != nil {
			t.Fatalf("linha de log não é JSON: %q (%v)", linha, err)
		}
		if registro["msg"] == msg {
			achado = registro
		}
	}
	if achado == nil {
		t.Fatalf("nenhum log com msg=%q em: %s", msg, buf.String())
	}
	return achado
}

func TestRequestID_PreservaIDValidoDaRequisicao(t *testing.T) {
	var idNoContexto string
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		idNoContexto, _ = RequestIDFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	req.Header.Set(HeaderRequestID, "req-cliente-123_ABC")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if got := w.Header().Get(HeaderRequestID); got != "req-cliente-123_ABC" {
		t.Errorf("header = %q, esperado o id enviado pelo cliente", got)
	}
	if idNoContexto != "req-cliente-123_ABC" {
		t.Errorf("contexto = %q, esperado o id enviado pelo cliente", idNoContexto)
	}
}

func TestRequestID_GeraQuandoAusenteOuInvalido(t *testing.T) {
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	casos := []struct {
		nome       string
		enviado    string
		esperaNovo bool
	}{
		{"ausente", "", true},
		{"invalido (espacos e simbolos)", "req com espaço!", true},
		{"longo demais", strings.Repeat("a", maxRequestIDLen+1), true},
		{"curto valido", "abc-1", false},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
			if c.enviado != "" {
				req.Header.Set(HeaderRequestID, c.enviado)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)

			got := w.Header().Get(HeaderRequestID)
			if got == "" {
				t.Fatal("resposta sem X-Request-ID")
			}
			if requestIDValido(got) != got {
				t.Errorf("X-Request-ID gerado inválido: %q", got)
			}
			if c.esperaNovo && got == c.enviado {
				t.Errorf("deveria ter gerado um id novo, mas manteve %q", c.enviado)
			}
			if !c.esperaNovo && got != c.enviado {
				t.Errorf("header = %q, esperado %q", got, c.enviado)
			}
		})
	}
}

// DEV-24: uma linha JSON por request com request_id, método, path, status,
// bytes, latência, IP e user_id quando autenticado.
func TestAccessLog_RegistraCamposEstruturadosComUserID(t *testing.T) {
	buf := capturarSlogJSON(t)

	auth := Authentication(qaUserSecret, qaActiveChecker{active: true})
	inner := auth(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok!"))
	})
	h := RequestID(AccessLog(inner))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users/me?token=segredo-na-query", nil)
	req.Header.Set(HeaderRequestID, "req-access-log-1")
	req.Header.Set("Authorization", "Bearer "+qaUserToken(t, 42))
	req.RemoteAddr = "203.0.113.10:54321"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200", w.Code)
	}

	log := ultimoLogJSON(t, buf, "http request")
	esperado := map[string]any{
		"request_id": "req-access-log-1",
		"method":     http.MethodGet,
		"path":       "/api/v1/users/me",
		"status":     float64(http.StatusOK),
		"bytes":      float64(3),
		"remote_ip":  "203.0.113.10",
		"user_id":    float64(42),
	}
	for campo, valor := range esperado {
		if log[campo] != valor {
			t.Errorf("log[%s] = %v, esperado %v (log completo: %v)", campo, log[campo], valor, log)
		}
	}
	if _, ok := log["latency_ms"]; !ok {
		t.Errorf("log sem latency_ms: %v", log)
	}
	if strings.Contains(buf.String(), "segredo-na-query") {
		t.Errorf("log vazou a query string: %s", buf.String())
	}
}

func TestAccessLog_SemAutenticacaoOmiteUserID(t *testing.T) {
	buf := capturarSlogJSON(t)

	h := RequestID(AccessLog(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/healthz", nil))

	log := ultimoLogJSON(t, buf, "http request")
	if _, presente := log["user_id"]; presente {
		t.Errorf("log sem autenticação não deveria ter user_id: %v", log)
	}
	if log["status"] != float64(http.StatusNoContent) {
		t.Errorf("status = %v, esperado 204", log["status"])
	}
}

// DEV-24: panic vira 500 genérico para o cliente, log com erro+stack+
// request_id para dentro, e o servidor continua servindo.
func TestRecover_PanicLogaStackComRequestIDENaoVazaAoCliente(t *testing.T) {
	buf := capturarSlogJSON(t)

	mux := http.NewServeMux()
	mux.HandleFunc("/panic", func(w http.ResponseWriter, r *http.Request) {
		panic("segredo-do-panic-dev24")
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	h := RequestID(AccessLog(Recover(mux)))

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set(HeaderRequestID, "req-do-panic-1")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, esperado 500", w.Code)
	}
	if strings.Contains(w.Body.String(), "segredo-do-panic") || strings.Contains(w.Body.String(), "panic") {
		t.Errorf("resposta vazou detalhe do panic: %s", w.Body.String())
	}
	if got := w.Header().Get(HeaderRequestID); got != "req-do-panic-1" {
		t.Errorf("X-Request-ID = %q, esperado req-do-panic-1", got)
	}

	logPanic := ultimoLogJSON(t, buf, "panic na requisição")
	if logPanic["request_id"] != "req-do-panic-1" {
		t.Errorf("log do panic sem request_id correto: %v", logPanic)
	}
	stack, _ := logPanic["stack"].(string)
	if !strings.Contains(stack, "chain.go") {
		t.Errorf("stack do panic não aponta para o Recover (chain.go): %q", stack)
	}

	// AccessLog enxerga o 500 do Recover (está fora dele na cadeia).
	logAcesso := ultimoLogJSON(t, buf, "http request")
	if logAcesso["status"] != float64(http.StatusInternalServerError) {
		t.Errorf("access log status = %v, esperado 500", logAcesso["status"])
	}

	// O servidor continua vivo para a próxima requisição.
	w2 := httptest.NewRecorder()
	h.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w2.Code != http.StatusOK {
		t.Errorf("após o panic, /healthz = %d, esperado 200", w2.Code)
	}
	if w2.Header().Get(HeaderRequestID) == "" {
		t.Error("/healthz depois do panic sem X-Request-ID")
	}
}
