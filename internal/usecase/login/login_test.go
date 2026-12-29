package login

import (
	"context"
	"errors"
	"testing"
	"time"

	"e-vendas/internal/domain"
	logindomain "e-vendas/internal/domain/login"
	"e-vendas/internal/security"
)

// fakeRepo simula a interface domain login.Repository para o teste do
// bloqueio de tentativas (DEV-62).
type fakeRepo struct {
	failures int
	last     time.Time
	recorded int
	cleared  int

	loginUser domain.User
	loginErr  error
}

func (f *fakeRepo) Login(ctx context.Context, email string) (domain.User, error) {
	if f.loginErr != nil {
		return domain.User{}, f.loginErr
	}
	return f.loginUser, nil
}

func (f *fakeRepo) LoginByCode(ctx context.Context, code string) (domain.User, error) {
	if f.loginErr != nil {
		return domain.User{}, f.loginErr
	}
	return f.loginUser, nil
}

func (f *fakeRepo) LoginByGoogle(ctx context.Context, email string) (domain.User, error) {
	if f.loginErr != nil {
		return domain.User{}, f.loginErr
	}
	if f.loginUser.ID == 0 {
		return domain.User{}, domain.ErrNotFound
	}
	return f.loginUser, nil
}

func (f *fakeRepo) CreateGoogleUser(ctx context.Context, name, email, passwordHash, avatarURL string) (domain.User, error) {
	f.loginUser = domain.User{
		ID:           99,
		Name:         name,
		Email:        email,
		AvatarURL:    avatarURL,
		PasswordHash: passwordHash,
		Active:       true,
	}
	return f.loginUser, nil
}

func (f *fakeRepo) UpdateAvatar(ctx context.Context, userID int, avatarURL string) error {
	f.loginUser.AvatarURL = avatarURL
	return nil
}

func (f *fakeRepo) CountLoginFailures(ctx context.Context, emailHash string) (int, time.Time, error) {
	return f.failures, f.last, nil
}

func (f *fakeRepo) RecordLoginFailure(ctx context.Context, emailHash, ip string) error {
	f.failures++
	f.recorded++
	f.last = time.Now()
	return nil
}

func (f *fakeRepo) ClearLoginFailures(ctx context.Context, emailHash string) error {
	f.cleared++
	f.failures = 0
	return nil
}

func novoFakeRepoComUsuario() *fakeRepo {
	senha, err := security.HashPassword("correta12345")
	if err != nil {
		panic(err)
	}
	return &fakeRepo{loginUser: domain.User{ID: 1, Name: "QA", Email: "qa@example.com", PasswordHash: string(senha), Active: true}}
}

// Tres tentativas com senha errada -> ErrInvalidCredentials; a quarta
// retorna TooManyAttemptsError (bloqueio) sem rodar o repositório de login.
func TestLogin_BloqueioAposTresFalhas(t *testing.T) {
	repo := novoFakeRepoComUsuario()
	uc := NewLoginUseCase(repo, []byte("chave-de-teste-para-jwt-secret-key-1234567890"))

	var err error
	for i := 1; i <= 3; i++ {
		_, _, err = uc.Login(context.Background(), "qa@example.com", "errada", false, "127.0.0.1")
		if !errors.Is(err, logindomain.ErrInvalidCredentials) {
			t.Fatalf("tentativa %d: err = %v, esperado ErrInvalidCredentials", i, err)
		}
	}

	if repo.recorded != 3 || repo.failures != 3 {
		t.Fatalf("esperado 3 falhas registradas, got %d (recorded) / %d (failures)", repo.recorded, repo.failures)
	}

	_, _, err = uc.Login(context.Background(), "qa@example.com", "errada", false, "127.0.0.1")
	var tooMany *logindomain.TooManyAttemptsError
	if !errors.As(err, &tooMany) {
		t.Fatalf("4a tentativa: err = %v, esperado TooManyAttemptsError", err)
	}
	if tooMany.RetryAfter <= 0 || tooMany.RetryAfter > 10*time.Minute {
		t.Fatalf("RetryAfter = %v, esperado entre 1s e 10min", tooMany.RetryAfter)
	}
}

// Com bloqueio vencido (ultima falha antiga) o login roda de novo.
func TestLogin_BloqueioVencidoContinua(t *testing.T) {
	repo := novoFakeRepoComUsuario()
	repo.failures = 3
	repo.last = time.Now().Add(-15 * time.Minute)

	uc := NewLoginUseCase(repo, []byte("chave-de-teste-para-jwt-secret-key-1234567890"))
	user, token, err := uc.Login(context.Background(), "qa@example.com", "correta12345", false, "127.0.0.1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if user.ID == 0 || token == "" {
		t.Fatalf("login válido sem token/user: %+v / %q", user, token)
	}
	if repo.cleared != 2 {
		t.Fatalf("esperado 2 ClearLoginFailures (limpeza da sequencia vencida + login válido), got %d", repo.cleared)
	}
}

// Login válido zera o contador de falhas.
func TestLogin_SucessoZeraFalhas(t *testing.T) {
	repo := novoFakeRepoComUsuario()
	repo.failures = 2
	uc := NewLoginUseCase(repo, []byte("chave-de-teste-para-jwt-secret-key-1234567890"))

	if _, _, err := uc.Login(context.Background(), "qa@example.com", "errada", false, "127.0.0.1"); !errors.Is(err, logindomain.ErrInvalidCredentials) {
		t.Fatalf("esperado ErrInvalidCredentials, got %v", err)
	}
	_, _, err := uc.Login(context.Background(), "qa@example.com", "correta12345", false, "127.0.0.1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if repo.cleared != 2 || repo.failures != 0 {
		t.Fatalf("esperado contador zerado, got cleared=%d failures=%d", repo.cleared, repo.failures)
	}
}
