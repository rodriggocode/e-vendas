package addresses

import (
	"context"
	"errors"
	"net/http"

	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type customerOwnerChecker func(ctx context.Context, customerID string, userID int) (bool, error)

func newCustomerOwnerChecker(db *pgxpool.Pool) customerOwnerChecker {
	return func(ctx context.Context, customerID string, userID int) (bool, error) {
		var pertence bool
		err := db.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM customers
				WHERE id = $1::uuid AND user_id = $2
			)`, customerID, userID).Scan(&pertence)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
				return false, nil // id inexistente ou malformado => nao encontrado
			}
			return false, err
		}
		return pertence, nil
	}
}

// autorizarCliente garante que o customer_id da URL pertence ao usuario
// autenticado antes de qualquer operacao de endereco. Responde 404 (e nao 403)
// para nao revelar a existencia de clientes de outras contas.
func (h *addressHandler) autorizarCliente(w http.ResponseWriter, r *http.Request, customerID string, userID int) bool {
	pertence, err := h.verificarDono(r.Context(), customerID, userID)
	if err != nil {
		shared.LogErroInterno(r.Context(), "addresses.owner_check", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return false
	}
	if !pertence {
		responses.ResponseError(w, http.StatusNotFound, "not_found", "nao encontrado")
		return false
	}
	return true
}
