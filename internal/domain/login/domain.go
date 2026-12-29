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

// ErrGoogleNotConfigured indica que as credenciais OAuth nao foram definidas.
var ErrGoogleNotConfigured = errors.New("login com google nao configurado")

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
	LoginByCode(ctx context.Context, code string) (domain.User, error)
	// LoginByGoogle busca o usuario pelo e-mail verificado pelo Google.
	LoginByGoogle(ctx context.Context, email string) (domain.User, error)
	// CreateGoogleUser cria uma conta para o usuario autenticado via Google
	// (senha aleatoria, nao utilizavel para login por senha).
	CreateGoogleUser(ctx context.Context, name, email, passwordHash, avatarURL string) (domain.User, error)
	// UpdateAvatar atualiza a foto de perfil (usada no login Google).
	UpdateAvatar(ctx context.Context, userID int, avatarURL string) error

	// DEV-62: contador de falhas para o bloqueio temporario de login.
	CountLoginFailures(ctx context.Context, emailHash string) (total int, ultima time.Time, err error)
	RecordLoginFailure(ctx context.Context, emailHash, ip string) error
	ClearLoginFailures(ctx context.Context, emailHash string) error
}
