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

func (us *LoginUseCase) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, err := us.repository.Login(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			_ = security.CheckPassword(string(dummyHash), password)
			return domain.User{}, "", ErrInvalidCredentials
		}
		return domain.User{}, "", fmt.Errorf("buscar usuário para login: %w", err)
	}

	err = security.CheckPassword(user.PasswordHash, password)
	if err != nil {
		return domain.User{}, "", ErrInvalidCredentials
	}
	if !user.Active {
		return domain.User{}, "", ErrInactiveUser
	}

	token, err := security.GenerationToken(user.ID, us.secretKey)
	if err != nil {
		return domain.User{}, "", fmt.Errorf("gerar token: %w", err)
	}

	return user, token, nil
}
