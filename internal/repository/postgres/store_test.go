package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"e-vendas/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

// DEV-30: Membership distingue papel, não-membro e loja inexistente.
func TestStoreMembership_PapelNaoMembroELojaInexistente(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewStoreRepository(pool)
	userRepo := NewUserRepository(pool)

	ctx := context.Background()

	emailDono := emailUnico(t)
	emailOutro := emailUnico(t)
	idDono, err := userRepo.CreateUser(ctx, domain.User{Name: "Dono", Email: emailDono, PasswordHash: "x"})
	if err != nil {
		t.Fatalf("criando usuário dono: %v", err)
	}
	idOutro, err := userRepo.CreateUser(ctx, domain.User{Name: "Outro", Email: emailOutro, PasswordHash: "x"})
	if err != nil {
		t.Fatalf("criando usuário outro: %v", err)
	}

	slug := fmt.Sprintf("loja-dev30-%d", time.Now().UnixNano())
	storeID := criarLoja(t, pool, slug)

	t.Cleanup(func() {
		limparStorePorID(t, pool, storeID)
		limparUsuario(t, pool, emailDono)
		limparUsuario(t, pool, emailOutro)
	})

	if _, err := pool.Exec(ctx,
		"INSERT INTO store_users (store_id, user_id, role) VALUES ($1, $2, 'owner')",
		storeID, idDono); err != nil {
		t.Fatalf("vinculando dono à loja: %v", err)
	}

	role, existe, err := repo.Membership(ctx, idDono, storeID)
	if err != nil || !existe || role != "owner" {
		t.Errorf("Membership(dono) = (%q, %v, %v), esperado (owner, true, nil)", role, existe, err)
	}

	role, existe, err = repo.Membership(ctx, idOutro, storeID)
	if err != nil || !existe || role != "" {
		t.Errorf("Membership(outro) = (%q, %v, %v), esperado (\"\", true, nil)", role, existe, err)
	}

	role, existe, err = repo.Membership(ctx, idOutro, "00000000-0000-4000-8000-000000000001")
	if err != nil || existe || role != "" {
		t.Errorf("Membership(loja inexistente) = (%q, %v, %v), esperado (\"\", false, nil)", role, existe, err)
	}
}

// DEV-54 vale também aqui: uuid malformado não pode vazar no erro retornado.
func TestStoreMembership_ErroSanitizado(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewStoreRepository(pool)

	_, _, err := repo.Membership(context.Background(), 1, "segredo-dev30-nao-uuid")
	if err == nil {
		t.Fatal("Membership com store_id inválido deveria falhar")
	}
	if !errors.Is(err, domain.ErrDB) {
		t.Errorf("erro = %v, esperado domain.ErrDB", err)
	}
	if strings.Contains(err.Error(), "segredo-dev30") {
		t.Errorf("erro vazou o valor enviado: %v", err)
	}
}

func limparStorePorID(t *testing.T, pool *pgxpool.Pool, id string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := pool.Exec(ctx, "DELETE FROM stores WHERE id = $1", id); err != nil {
		t.Logf("limpeza da loja %s: %v", id, err)
	}
}
