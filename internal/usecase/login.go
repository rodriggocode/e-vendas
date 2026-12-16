package usecase

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/security"
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidCredentials = errors.New("email ou senha invalidos")
	ErrInactiveUser       = errors.New("usuario invativo")
)

var dummyHash, _ = security.HashPassword("senha-dummy-nao-usada")

type LoginUseCase struct {
	repository domain.LoginRepository
	secretKey  []byte
}

func NewLoginUseCase(repository domain.LoginRepository, secretKey []byte) *LoginUseCase {
	return &LoginUseCase{
		repository: repository,
		secretKey:  secretKey,
	}
}

func (us *LoginUseCase) Login(ctx context.Context, email, password string, lembrar bool) (domain.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := us.repository.Login(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_ = security.CheckPassword(string(dummyHash), password)
			return domain.User{}, "", ErrInvalidCredentials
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
		return domain.User{}, "", ErrInvalidCredentials
	}
	if !user.Active {
		return domain.User{}, "", ErrInactiveUser
	}

	token, err := security.GenerationTokenLembrar(user.ID, us.secretKey, lembrar)
	if err != nil {
		return domain.User{}, "", fmt.Errorf("gerar token: %w", err)
	}

	return user, token, nil
}
