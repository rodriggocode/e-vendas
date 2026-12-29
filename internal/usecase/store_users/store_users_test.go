package store_users

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"e-vendas/internal/domain"
	sd "e-vendas/internal/domain/store_users"
)

// fakeRepoUpdateUsers so implementa o que o Update usa; o resto e stub.
type fakeRepoUpdateUsers struct {
	role         string
	updateCalls  int
	lastUpdates  sd.StoreUserUpdates
	member       *sd.StoreUser
	membershipEr error
}

func (f *fakeRepoUpdateUsers) Membership(ctx context.Context, userID int, storeID string) (string, bool, error) {
	if f.membershipEr != nil {
		return "", false, f.membershipEr
	}
	return f.role, true, nil
}
func (f *fakeRepoUpdateUsers) Create(ctx context.Context, su *sd.StoreUser) error { return nil }
func (f *fakeRepoUpdateUsers) List(ctx context.Context, storeID string) ([]sd.StoreUser, error) {
	return nil, nil
}
func (f *fakeRepoUpdateUsers) Get(ctx context.Context, storeID string, userID int) (*sd.StoreUser, error) {
	if f.member != nil {
		return f.member, nil
	}
	return &sd.StoreUser{UserID: userID, StoreID: storeID}, nil
}
func (f *fakeRepoUpdateUsers) Update(ctx context.Context, storeID string, userID int, updates sd.StoreUserUpdates) error {
	f.updateCalls++
	f.lastUpdates = updates
	return nil
}
func (f *fakeRepoUpdateUsers) Delete(ctx context.Context, storeID string, userID int) error {
	return nil
}
func (f *fakeRepoUpdateUsers) SalesReport(ctx context.Context, storeID string, from, to time.Time) ([]sd.SalesReportItem, error) {
	return nil, nil
}

func strPtrUpdateUsers(s string) *string { return &s }

func TestUpdate_PasswordValidaRepasse(t *testing.T) {
	repo := &fakeRepoUpdateUsers{role: "owner"}
	uc := NewUseCase(repo)
	_, err := uc.Update(context.Background(), "store-1", 42, 7, UpdateInput{
		Password: strPtrUpdateUsers("senha-nova-123"),
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if repo.updateCalls != 1 {
		t.Fatalf("updateCalls = %d, esperado 1", repo.updateCalls)
	}
	if repo.lastUpdates.Password == nil || *repo.lastUpdates.Password != "senha-nova-123" {
		t.Errorf("Password repassado = %v, esperado senha-nova-123", repo.lastUpdates.Password)
	}
}

func TestUpdate_PasswordVaziaOuNilMantemAtual(t *testing.T) {
	for _, tc := range []struct {
		name string
		in   UpdateInput
	}{
		{"nil", UpdateInput{}},
		{"vazia", UpdateInput{Password: strPtrUpdateUsers("")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepoUpdateUsers{role: "owner"}
			_, err := NewUseCase(repo).Update(context.Background(), "store-1", 42, 7, tc.in)
			if err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if repo.lastUpdates.Password != nil {
				t.Errorf("Password = %q, esperado nil (nao alterar)", *repo.lastUpdates.Password)
			}
		})
	}
}

func TestUpdate_PasswordForaDaFaixaRejeita(t *testing.T) {
	for _, tc := range []struct {
		name     string
		password string
	}{
		{"curta_7", "1234567"},
		{"longa_73", strings.Repeat("a", 73)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeRepoUpdateUsers{role: "owner"}
			_, err := NewUseCase(repo).Update(context.Background(), "store-1", 42, 7, UpdateInput{
				Password: strPtrUpdateUsers(tc.password),
			})
			var vErr *domain.ValidationError
			if !errors.As(err, &vErr) {
				t.Fatalf("erro = %v, esperado ValidationError", err)
			}
			if repo.updateCalls != 0 {
				t.Error("repo.Update nao deveria ser chamado com senha invalida")
			}
		})
	}
}

func TestUpdate_PasswordNosLimitesAceita(t *testing.T) {
	for _, n := range []int{8, 72} {
		repo := &fakeRepoUpdateUsers{role: "owner"}
		_, err := NewUseCase(repo).Update(context.Background(), "store-1", 42, 7, UpdateInput{
			Password: strPtrUpdateUsers(strings.Repeat("a", n)),
		})
		if err != nil {
			t.Errorf("senha de %d caracteres rejeitada: %v", n, err)
		}
		if repo.updateCalls != 1 {
			t.Errorf("senha de %d caracteres: updateCalls = %d, esperado 1", n, repo.updateCalls)
		}
	}
}

func TestUpdate_NaoOwnerNaoAlteraSenha(t *testing.T) {
	repo := &fakeRepoUpdateUsers{role: "seller"}
	_, err := NewUseCase(repo).Update(context.Background(), "store-1", 42, 7, UpdateInput{
		Password: strPtrUpdateUsers("senha-nova-123"),
	})
	var vErr *domain.ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("erro = %v, esperado ValidationError", err)
	}
	if repo.updateCalls != 0 {
		t.Error("repo.Update nao deveria ser chamado por nao-owner")
	}
}
