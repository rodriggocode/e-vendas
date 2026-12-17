package login

import (
	"context"
	"errors"
	"time"

	"e-vendas/internal/domain"
)

var (
	ErrInvalidCredentials = errors.New("email ou senha invalidos")
	ErrInactiveUser       = errors.New("usuario invativo")
)

// TooManyAttemptsError indica bloqueio temporario por excesso de falhas de
// login (DEV-62). O handler traduz em 429 com Retry-After.
type TooManyAttemptsError struct {
	RetryAfter time.Duration
}

func (e *TooManyAttemptsError) Error() string {
	return "muitas tentativas de login, tente novamente depois"
}

type Repository interface {
	Login(ctx context.Context, email string) (domain.User, error)

	// DEV-62: contador de falhas para o bloqueio temporario de login.
	CountLoginFailures(ctx context.Context, emailHash string) (total int, ultima time.Time, err error)
	RecordLoginFailure(ctx context.Context, emailHash, ip string) error
	ClearLoginFailures(ctx context.Context, emailHash string) error
}
