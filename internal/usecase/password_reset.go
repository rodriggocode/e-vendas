package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"e-vendas/internal/domain"
	logindomain "e-vendas/internal/domain/login"
	"e-vendas/internal/mailer"
	"e-vendas/internal/security"
)

type PasswordResetUseCase struct {
	users    logindomain.Repository
	resets   domain.PasswordResetRepository
	mailer   mailer.Mailer
	frontURL string
}

func NewPasswordResetUseCase(users logindomain.Repository, resets domain.PasswordResetRepository, m mailer.Mailer, frontURL string) *PasswordResetUseCase {
	return &PasswordResetUseCase{
		users:    users,
		resets:   resets,
		mailer:   m,
		frontURL: strings.TrimRight(frontURL, "/"),
	}
}

func tokenHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// ForgotPassword gera um token de uso unico (1h) e envia o link por e-mail.
// E-mail nao cadastrado retorna domain.ErrNotFound (decisao de produto:
// mensagem explicita no front; em troca, revela se a conta existe).
func (uc *PasswordResetUseCase) ForgotPassword(ctx context.Context, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return &domain.ValidationError{Message: "e-mail inválido"}
	}

	user, err := uc.users.Login(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrNotFound
		}
		if errors.Is(err, domain.ErrDB) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return fmt.Errorf("password_reset.lookup: %w", domain.ErrDB)
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Errorf("password_reset.token: %w", domain.ErrDB)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)

	if err := uc.resets.InvalidateResetTokens(ctx, user.ID); err != nil {
		return wrapResetErr("password_reset.invalidate", err)
	}
	if err := uc.resets.CreateResetToken(ctx, user.ID, tokenHash(token), time.Now().Add(time.Hour)); err != nil {
		return wrapResetErr("password_reset.create_token", err)
	}

	link := uc.frontURL + "/nova-senha?token=" + token
	if err := uc.mailer.SendPasswordReset(ctx, user.Email, link); err != nil {
		// Compensacao: o link nao saiu, o token nao pode ficar valido.
		_ = uc.resets.InvalidateResetTokens(ctx, user.ID)
		return fmt.Errorf("password_reset.send: %w", domain.ErrDB)
	}
	return nil
}

// ResetPassword valida o token (hash, expiracao, nao usado) e troca a senha.
func (uc *PasswordResetUseCase) ResetPassword(ctx context.Context, token, newPassword string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return &domain.ValidationError{Message: "token invalido ou expirado"}
	}
	if len(newPassword) < 8 {
		return &domain.ValidationError{Message: "a senha deve ter no mínimo 8 caracteres"}
	}
	if len(newPassword) > 72 {
		return &domain.ValidationError{Message: "a senha deve ter no máximo 72 caracteres"}
	}

	hash, err := security.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("password_reset.hash: %w", domain.ErrDB)
	}

	userID, err := uc.resets.ResetPassword(ctx, tokenHash(token), string(hash))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return &domain.ValidationError{Message: "token invalido ou expirado"}
		}
		return wrapResetErr("password_reset.reset", err)
	}

	// Sessao antiga nao sobrevive a troca de senha: revoga (neste
	// processo) todo token do usuario emitido ate agora.
	security.RevokeUserTokensBefore(userID, time.Now())
	return nil
}

func wrapResetErr(op string, err error) error {
	if errors.Is(err, domain.ErrDB) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return fmt.Errorf("%s: %w", op, domain.ErrDB)
}
