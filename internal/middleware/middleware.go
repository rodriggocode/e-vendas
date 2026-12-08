package middleware

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/responses"
	"e-vendas/internal/security"
)

type ctxKey struct{}

// AdminChecker é implementado pelo repositório de usuários.
type AdminChecker interface {
	IsActiveAdmin(ctx context.Context, id int) (bool, error)
}

type ActiveChecker interface {
	IsActive(ctx context.Context, id int) (bool, error)
}

// UserIDFromContext devolve o id do usuário autenticado (vem do token).
func UserIDFromContext(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(ctxKey{}).(int)
	return id, ok && id > 0
}

// logErroInterno registra a falha com campos seguros (operação, tipo
// classificado e id do usuário), sem nunca logar err.Error() — a mensagem
// de baixo nível pode conter parâmetros da query.
func logErroInterno(ctx context.Context, op string, err error, userID int) {
	tipo := fmt.Sprintf("%T", err)
	switch {
	case errors.Is(err, domain.ErrDB):
		tipo = "db"
	case errors.Is(err, context.Canceled):
		tipo = "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		tipo = "context_deadline_exceeded"
	}

	attrs := []any{"op", op}
	if rid, ok := RequestIDFromContext(ctx); ok {
		attrs = append(attrs, "request_id", rid)
	}
	attrs = append(attrs, "erro_tipo", tipo)
	if userID > 0 {
		attrs = append(attrs, "user_id", userID)
	}

	slog.ErrorContext(ctx, "erro interno", attrs...)
}

func Authentication(secretKey []byte, checker ActiveChecker) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, err := autenticar(r, secretKey)
			if err != nil {
				responses.ResponseError(
					w,
					http.StatusUnauthorized,
					"unauthorized",
					"token inválido ou ausente",
				)
				return
			}

			active, err := checker.IsActive(r.Context(), id)
			if err != nil {
				logErroInterno(r.Context(), "users.is_active", err, id)
				responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")

				return
			}

			if !active {
				responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
				return
			}

			// Grava no holder do AccessLog (se o RequestID estiver na cadeia)
			// para o log da requisição sair com o user_id.
			if info, ok := r.Context().Value(accessInfoCtxKey{}).(*accessInfo); ok && info != nil {
				info.userID = id
			}

			ctx := context.WithValue(r.Context(), ctxKey{}, id)
			next(w, r.WithContext(ctx))
		}
	}
}

func autenticar(r *http.Request, secretKey []byte) (int, error) {
	if err := security.ValidateToken(r, secretKey); err != nil {
		return 0, err
	}

	return security.ExtractUserID(r, secretKey)
}

// RequireAdmin deve rodar DEPOIS do Authentication (precisa do id no contexto).

func RequireAdmin(checker AdminChecker) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			id, ok := UserIDFromContext(r.Context())
			if !ok {
				responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token inválido ou ausente")
				return
			}

			isAdmin, err := checker.IsActiveAdmin(r.Context(), id)
			if err != nil {
				logErroInterno(r.Context(), "users.is_active_admin", err, id)
				responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
				return
			}

			if !isAdmin {
				responses.ResponseError(w, http.StatusForbidden, "forbidden", "acesso negado")
				return
			}

			next(w, r)
		}
	}
}
