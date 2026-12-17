package login

import (
	"context"
	"crypto/sha256"
	"e-vendas/internal/domain"
	logindomain "e-vendas/internal/domain/login"
	"e-vendas/internal/security"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var dummyHash, _ = security.HashPassword("senha-dummy-nao-usada")

const (
	maxLoginFailures   = 3
	loginBlockDuration = 10 * time.Minute
)

type LoginUseCase struct {
	repository logindomain.Repository
	secretKey  []byte
}

func NewLoginUseCase(repository logindomain.Repository, secretKey []byte) *LoginUseCase {
	return &LoginUseCase{
		repository: repository,
		secretKey:  secretKey,
	}
}

func (us *LoginUseCase) Login(ctx context.Context, email, password string, lembrar bool, ip string) (domain.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	emailHash := hashEmail(email)

	// DEV-62: bloqueia ANTES de buscar usuario e rodar bcrypt.
	tentativas, ultima, err := us.repository.CountLoginFailures(ctx, emailHash)
	if err != nil {
		return domain.User{}, "", err
	}
	if tentativas >= maxLoginFailures {
		espera := loginBlockDuration - time.Since(ultima)
		if espera > 0 {
			return domain.User{}, "", &logindomain.TooManyAttemptsError{RetryAfter: espera}
		}
		// bloqueio vencido: zera a contagem e segue
		_ = us.repository.ClearLoginFailures(ctx, emailHash)
	} else if tentativas > 0 && time.Since(ultima) > loginBlockDuration {
		// falhas antigas fora da janela nao contam para a sequencia
		_ = us.repository.ClearLoginFailures(ctx, emailHash)
	}

	user, err := us.repository.Login(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_ = security.CheckPassword(string(dummyHash), password)
			_ = us.repository.RecordLoginFailure(ctx, emailHash, ip)
			return domain.User{}, "", logindomain.ErrInvalidCredentials
		}
		// Segunda barreira (DEV-54): o repositório já sanitiza, mas erro
		// desconhecido nunca é encadeado daqui para cima — ele pode conter
		// parâmetros da query. Sentinelas seguras são preservadas como estão.
		if errors.Is(err, domain.ErrDB) ||
			errors.Is(err, context.Canceled) ||
			errors.Is(err, context.DeadlineExceeded) {
			return domain.User{}, "", err
		}
		return domain.User{}, "", fmt.Errorf("users.login: %w", domain.ErrDB)
	}

	err = security.CheckPassword(user.PasswordHash, password)
	if err != nil {
		_ = us.repository.RecordLoginFailure(ctx, emailHash, ip)
		return domain.User{}, "", logindomain.ErrInvalidCredentials
	}
	if !user.Active {
		return domain.User{}, "", logindomain.ErrInactiveUser
	}

	if err := us.repository.ClearLoginFailures(ctx, emailHash); err != nil {
		return domain.User{}, "", err
	}

	token, err := security.GenerationTokenLembrar(user.ID, us.secretKey, lembrar)
	if err != nil {
		return domain.User{}, "", fmt.Errorf("gerar token: %w", err)
	}

	return user, token, nil
}

func hashEmail(email string) string {
	sum := sha256.Sum256([]byte(email))
	return hex.EncodeToString(sum[:])
}
