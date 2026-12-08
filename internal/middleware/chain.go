package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"

	"e-vendas/internal/responses"
)

// Recover evita que um panic derrube a requisição sem resposta e registra o erro.
func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec) // sinal legítimo do net/http, não é bug
			}
			slog.ErrorContext(r.Context(), "panic na requisição",
				"request_id", valorRequestID(r.Context()),
				"method", r.Method, "path", r.URL.Path,
				"erro", rec, "stack", string(debug.Stack()))
			responses.ResponseError(w, http.StatusInternalServerError,
				"internal_error", "erro interno")
		}()
		next.ServeHTTP(w, r)
	})
}

// SecurityHeaders: API só devolve JSON, então a CSP pode ser bem restritiva.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		if r.TLS != nil { // atrás de proxy, o HSTS deve ser posto no proxy
			h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		next.ServeHTTP(w, r)
	})
}

// CORS fail-closed: lista vazia nega qualquer origem cross-origin.
func CORS(origins []string) func(http.Handler) http.Handler {
	permitidas := make(map[string]bool, len(origins))
	for _, o := range origins {
		permitidas[strings.TrimSpace(o)] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" { // chamada same-origin ou fora de navegador
				next.ServeHTTP(w, r)
				return
			}

			w.Header().Add("Vary", "Origin")
			preflight := r.Method == http.MethodOptions &&
				r.Header.Get("Access-Control-Request-Method") != ""

			if !permitidas[origin] {
				if preflight {
					w.WriteHeader(http.StatusForbidden)
					return
				}
				next.ServeHTTP(w, r) // sem headers CORS: o navegador bloqueia a leitura
				return
			}

			w.Header().Set("Access-Control-Allow-Origin", origin)
			if preflight {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE,OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
				w.Header().Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
