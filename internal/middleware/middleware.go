package middleware

import (
	"context"
	"e-vendas/internal/responses"
	"e-vendas/internal/security"
	"log"
	"net/http"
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

func Logger(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("\n %s %s %s", r.Method, r.RequestURI, r.Host)
		next(w, r)
	}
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
				log.Println(err)
				responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")

				return
			}

			if !active {
				responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
				return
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
				log.Println(err)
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
