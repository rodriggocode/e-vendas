package postgres

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"e-vendas/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

// erroDB sanitiza um erro do pgx antes que ele saia do repositório.
//
// O Postgres pode embutir valores da linha violada nos campos Detail/Hint
// do PgError (ex.: e-mail em chave duplicada, linha completa com
// password_hash em CHECK), então o erro original nunca é encadeado com %w
// nem logado. O log interno guarda apenas campos seguros: operação, tipo
// do erro e, quando houver, o SQLSTATE. O erro retornado carrega somente
// a operação e uma sentinela do domínio (domain.ErrDB — ou o sentinela do
// próprio context, cuja mensagem não contém parâmetros).
func erroDB(ctx context.Context, op string, err error) error {
	attrs := []any{
		"op", op,
		"erro_tipo", fmt.Sprintf("%T", err),
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code != "" {
		attrs = append(attrs, "sqlstate", pgErr.Code)
	}

	slog.ErrorContext(ctx, "erro de banco de dados", attrs...)

	switch {
	case errors.Is(err, context.Canceled):
		return fmt.Errorf("%s: %w", op, context.Canceled)
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("%s: %w", op, context.DeadlineExceeded)
	default:
		return fmt.Errorf("%s: %w", op, domain.ErrDB)
	}
}


func ErroDB(ctx context.Context, op string, err error) error{
	return erroDB(ctx, op, err)
}