package domain

import (
	"context"
	"time"
)

// PasswordResetRepository persiste os tokens de recuperacao de senha
// (tabela password_resets). O token em claro nunca e salvo: tokenHash.
type PasswordResetRepository interface {
	CreateResetToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error
	InvalidateResetTokens(ctx context.Context, userID int) error
	// ResetPassword troca a senha e consome os tokens do usuario numa
	// transacao. ErrNotFound se o token for invalido, expirado ou ja usado.
	ResetPassword(ctx context.Context, tokenHash, passwordHash string) error
}
