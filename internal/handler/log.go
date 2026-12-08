package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"e-vendas/internal/domain"
	"e-vendas/internal/middleware"
)

// logErroInterno registra uma falha interna com campos seguros: operação,
// tipo classificado do erro e, quando houver, o id do usuário. Nunca loga
// err.Error() — a mensagem do erro de baixo nível pode conter parâmetros
// da query (nome, e-mail, telefone, hash de senha). userID <= 0 é omitido.
func logErroInterno(ctx context.Context, op string, err error, userID int) {
	attrs := []any{
		"op", op,
		"erro_tipo", tipoDoErro(err),
	}
	if rid, ok := middleware.RequestIDFromContext(ctx); ok {
		attrs = append(attrs, "request_id", rid)
	}
	if userID > 0 {
		attrs = append(attrs, "user_id", userID)
	}

	slog.ErrorContext(ctx, "erro interno", attrs...)
}

func tipoDoErro(err error) string {
	switch {
	case errors.Is(err, domain.ErrDB):
		return "db"
	case errors.Is(err, context.Canceled):
		return "context_canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "context_deadline_exceeded"
	default:
		return fmt.Sprintf("%T", err)
	}
}
