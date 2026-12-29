package login

import (
	"context"
	"crypto/rand"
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
	return us.authenticate(ctx, email, email, password, lembrar, ip, us.repository.Login)
}

// LoginByCode autentica o funcionário pelo código de 7 dígitos (users.login_code).
// Usa o mesmo bloqueio de tentativas do login por e-mail, mas com namespace de
// hash próprio ("code:") para não misturar as contagens dos dois fluxos.
func (us *LoginUseCase) LoginByCode(ctx context.Context, code, password string, lembrar bool, ip string) (domain.User, string, error) {
	code = strings.TrimSpace(code)
	return us.authenticate(ctx, code, "code:"+code, password, lembrar, ip, us.repository.LoginByCode)
}

// LoginGoogle autentica (ou cria) o usuario a partir do e-mail verificado
// pelo Google. Nao exige senha: a conta recem-criada recebe um hash aleatorio
// de 32 bytes, impossivel de adivinhar e sem relacao com o code do OAuth.
func (us *LoginUseCase) LoginGoogle(ctx context.Context, email, name, avatarURL string) (domain.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return domain.User{}, "", logindomain.ErrInvalidCredentials
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = strings.Split(email, "@")[0]
	}
	avatarURL = strings.TrimSpace(avatarURL)

	user, err := us.repository.LoginByGoogle(ctx, email)
	if errors.Is(err, domain.ErrNotFound) {
		segredo := make([]byte, 32)
		if _, err := rand.Read(segredo); err != nil {
			return domain.User{}, "", fmt.Errorf("gerar senha aleatoria: %w", err)
		}
		hash, err := security.HashPassword(hex.EncodeToString(segredo))
		if err != nil {
			return domain.User{}, "", fmt.Errorf("hash da senha: %w", err)
		}
		user, err = us.repository.CreateGoogleUser(ctx, name, email, string(hash), avatarURL)
		if err != nil {
			return domain.User{}, "", fmt.Errorf("criar usuario google: %w", err)
		}
	} else if err != nil {
		return domain.User{}, "", err
	} else if avatarURL != "" && user.AvatarURL != avatarURL {
		// Atualiza a foto quando o Google devolve uma nova.
		if err := us.repository.UpdateAvatar(ctx, user.ID, avatarURL); err == nil {
			user.AvatarURL = avatarURL
		}
	}

	if !user.Active {
		return domain.User{}, "", logindomain.ErrInactiveUser
	}

	token, err := security.GenerationTokenLembrar(user.ID, us.secretKey, false)
	if err != nil {
		return domain.User{}, "", fmt.Errorf("gerar token: %w", err)
	}

	return user, token, nil
}

func (us *LoginUseCase) authenticate(
	ctx context.Context,
	credential, attemptKey, password string,
	lembrar bool,
	ip string,
	lookup func(context.Context, string) (domain.User, error),
) (domain.User, string, error) {
	emailHash := hashEmail(attemptKey)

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

	user, err := lookup(ctx, credential)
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
