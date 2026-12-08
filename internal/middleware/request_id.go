package middleware

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// HeaderRequestID é o header propagado/devolvido em toda resposta (DEV-24).
const HeaderRequestID = "X-Request-ID"

const maxRequestIDLen = 64

type requestIDCtxKey struct{}
type accessInfoCtxKey struct{}

// accessInfo é um holder mutável criado pelo RequestID: o Authentication
// grava o user_id nele, e o AccessLog (que está fora do Authentication na
// cadeia) lê o valor ao final da requisição, já que o contexto com o
// user_id só existe no escopo interno do handler.
type accessInfo struct {
	userID int
}

// RequestID lê o X-Request-ID de entrada (se vier válido e limitado) ou
// gera um UUID v4, grava no contexto e devolve no header da resposta.
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := requestIDValido(r.Header.Get(HeaderRequestID))
		if id == "" {
			id = gerarRequestID()
		}

		w.Header().Set(HeaderRequestID, id)

		ctx := context.WithValue(r.Context(), requestIDCtxKey{}, id)
		ctx = context.WithValue(ctx, accessInfoCtxKey{}, &accessInfo{})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFromContext devolve o request_id da requisição, se houver.
func RequestIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDCtxKey{}).(string)
	return id, ok && id != ""
}

func requestIDValido(id string) string {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > maxRequestIDLen {
		return ""
	}
	for _, c := range id {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '-' || c == '_' || c == '.':
		default:
			return ""
		}
	}
	return id
}

func gerarRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand nunca deveria falhar; o fallback mantém um id único
		// o suficiente para correlação de logs.
		return fmt.Sprintf("req-%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40 // versão 4
	b[8] = (b[8] & 0x3f) | 0x80 // variante RFC 4122
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// AccessLog registra uma linha estruturada por requisição: request_id,
// método, path (sem query), status, bytes, latência, IP remoto e user_id
// quando autenticado. Deve ficar dentro do RequestID e fora do Recover,
// para enxergar o 500 gerado pelo Recover numa rota que panica.
func AccessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

		next.ServeHTTP(rec, r)

		attrs := []any{
			"request_id", valorRequestID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"bytes", rec.bytes,
			"latency_ms", time.Since(inicio).Milliseconds(),
			"remote_ip", clientIP(r, nil),
		}
		if info, ok := r.Context().Value(accessInfoCtxKey{}).(*accessInfo); ok && info != nil && info.userID > 0 {
			attrs = append(attrs, "user_id", info.userID)
		}

		if rec.status >= http.StatusInternalServerError {
			slog.ErrorContext(r.Context(), "http request", attrs...)
		} else {
			slog.InfoContext(r.Context(), "http request", attrs...)
		}
	})
}

// Logger mantém o nome/signature antigos sobre o AccessLog estruturado.
func Logger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		AccessLog(next).ServeHTTP(w, r)
	}
}

func valorRequestID(ctx context.Context) string {
	id, _ := RequestIDFromContext(ctx)
	return id
}

// statusRecorder captura status e bytes escritos, preservando a cadeia de
// Unwrap para http.ResponseController (Flusher etc.) continuar funcionando.
type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int64
	wroteHeader bool
}

func (rec *statusRecorder) WriteHeader(code int) {
	if rec.wroteHeader {
		return
	}
	rec.status = code
	rec.wroteHeader = true
	rec.ResponseWriter.WriteHeader(code)
}

func (rec *statusRecorder) Write(b []byte) (int, error) {
	if !rec.wroteHeader {
		rec.WriteHeader(http.StatusOK)
	}
	n, err := rec.ResponseWriter.Write(b)
	rec.bytes += int64(n)
	return n, err
}

func (rec *statusRecorder) Flush() {
	if !rec.wroteHeader {
		rec.WriteHeader(http.StatusOK)
	}
	if f, ok := rec.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (rec *statusRecorder) Unwrap() http.ResponseWriter {
	return rec.ResponseWriter
}
