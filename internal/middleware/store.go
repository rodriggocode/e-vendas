package middleware

import (
	"context"
	"net/http"

	"e-vendas/internal/responses"
)

// StoreMemberChecker é implementado pelo repositório de lojas: devolve o
// papel do usuário na loja ("" quando não é membro) e se a loja existe.
type StoreMemberChecker interface {
	Membership(ctx context.Context, userID int, storeID string) (role string, storeExists bool, err error)
}

type storeCtxKey struct{}

type storeInfo struct {
	id   string
	role string
}

// StoreIDFromContext devolve o store_id validado pelo RequireStoreMember.
func StoreIDFromContext(ctx context.Context) (string, bool) {
	info, ok := ctx.Value(storeCtxKey{}).(storeInfo)
	return info.id, ok && info.id != ""
}

// StoreRoleFromContext devolve o papel do usuário na loja (owner/staff).
func StoreRoleFromContext(ctx context.Context) (string, bool) {
	info, ok := ctx.Value(storeCtxKey{}).(storeInfo)
	return info.role, ok && info.role != ""
}

// RequireStoreMember autoriza o acesso à loja do path ({store_id}).
// Deve rodar DEPOIS do Authentication, que só então põe o user_id no
// contexto. Admin da plataforma NÃO bypassa loja aqui — rotas admin são
// explícitas e usam RequireAdmin.
//
//   - sem user_id no contexto: 401
//   - store_id malformado: 400
//   - loja inexistente: 404
//   - usuário sem vínculo com a loja: 403
//   - membro: segue com store_id e papel no contexto
func RequireStoreMember(checker StoreMemberChecker) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token inválido ou ausente")
				return
			}

			storeID := r.PathValue("store_id")
			if !uuidValido(storeID) {
				responses.ResponseError(w, http.StatusBadRequest, "invalid_store_id", "store_id inválido")
				return
			}

			role, exists, err := checker.Membership(r.Context(), userID, storeID)
			if err != nil {
				logErroInterno(r.Context(), "stores.membership", err, userID)
				responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
				return
			}
			if !exists {
				responses.ResponseError(w, http.StatusNotFound, "not_found", "loja não encontrada")
				return
			}
			if role == "" {
				responses.ResponseError(w, http.StatusForbidden, "forbidden", "acesso negado")
				return
			}

			ctx := context.WithValue(r.Context(), storeCtxKey{}, storeInfo{id: storeID, role: role})
			next(w, r.WithContext(ctx))
		}
	}
}

// uuidValido aceita o formato canônico com hífens ou 32 hexadecimais puros.
func uuidValido(s string) bool {
	hex := func(c byte) bool {
		return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
	}

	switch len(s) {
	case 36:
		for i := 0; i < len(s); i++ {
			if i == 8 || i == 13 || i == 18 || i == 23 {
				if s[i] != '-' {
					return false
				}
				continue
			}
			if !hex(s[i]) {
				return false
			}
		}
		return true
	case 32:
		for i := 0; i < len(s); i++ {
			if !hex(s[i]) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
