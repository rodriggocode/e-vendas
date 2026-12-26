package store_users

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"e-vendas/internal/domain"
	sd "e-vendas/internal/domain/store_users"
	"e-vendas/internal/repository/postgres"
	"e-vendas/internal/security"
)

func novaPoolUpdateSenha(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL não definida; pulando teste de integração")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("abrindo pool: %v", err)
	}

	t.Cleanup(func() { pool.Close() })
	return pool
}

func hashDoUsuario(t *testing.T, pool *pgxpool.Pool, userID int) string {
	t.Helper()
	var hash string
	err := pool.QueryRow(context.Background(),
		`SELECT password_hash FROM users WHERE id = $1`, userID).Scan(&hash)
	if err != nil {
		t.Fatalf("lendo password_hash do usuario %d: %v", userID, err)
	}
	return hash
}

// TestUpdate_Password prova a troca de senha do PUT de vendedores no banco:
// senha preenchida vira hash novo, nil/"" mantem a atual, e usuario sem
// vinculo com a loja nao e alterado (ErrNotFound, nada gravado).
func TestUpdate_Password(t *testing.T) {
	pool := novaPoolUpdateSenha(t)
	ctx := context.Background()
	repo := NewRepository(pool)
	sufixo := time.Now().UnixNano()

	var storeID string
	err := pool.QueryRow(ctx, `
		INSERT INTO stores (name, slug, accepts_pickup, accepted_payment_methods)
		VALUES ($1, $2, true, ARRAY['pix']::text[])
		RETURNING id::text
	`, "Loja Teste Update Senha", fmt.Sprintf("teste-update-senha-%d", sufixo)).Scan(&storeID)
	if err != nil {
		t.Fatalf("inserindo loja de teste: %v", err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, `DELETE FROM stores WHERE id = $1::uuid`, storeID)
	})

	mkUser := func(rotulo, senha string) int {
		hash, err := security.HashPassword(senha)
		if err != nil {
			t.Fatalf("hash da senha inicial: %v", err)
		}
		var id int
		err = pool.QueryRow(ctx, `
			INSERT INTO users (name, email, password_hash)
			VALUES ($1, $2, $3) RETURNING id
		`, rotulo, fmt.Sprintf("teste-%s-%d@exemplo.local", rotulo, sufixo), string(hash)).Scan(&id)
		if err != nil {
			t.Fatalf("inserindo usuario %s: %v", rotulo, err)
		}
		t.Cleanup(func() {
			pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
		})
		return id
	}

	sellerID := mkUser("funcionario", "senha-atual-123")
	outsiderID := mkUser("externo", "senha-externa-123")

	if _, err := pool.Exec(ctx, `
		INSERT INTO store_users (store_id, user_id, role) VALUES ($1::uuid, $2, 'seller')
	`, storeID, sellerID); err != nil {
		t.Fatalf("inserindo vinculo loja-usuario: %v", err)
	}

	hashOriginal := hashDoUsuario(t, pool, sellerID)

	// 1) Senha preenchida: grava hash bcrypt da nova senha.
	nova := "senha-nova-456"
	if err := repo.Update(ctx, storeID, sellerID, sd.StoreUserUpdates{Password: &nova}); err != nil {
		t.Fatalf("Update com password: %v", err)
	}
	hashNovo := hashDoUsuario(t, pool, sellerID)
	if hashNovo == hashOriginal {
		t.Fatal("password_hash nao mudou apos Update com password")
	}
	if err := security.CheckPassword(hashNovo, nova); err != nil {
		t.Errorf("nova senha nao confere com o hash gravado: %v", err)
	}
	if err := security.CheckPassword(hashNovo, "senha-atual-123"); err == nil {
		t.Error("senha antiga continua valendo apos a troca")
	}

	// 2) nil e "" mantem a senha atual.
	vazia := ""
	for _, p := range []*string{nil, &vazia} {
		if err := repo.Update(ctx, storeID, sellerID, sd.StoreUserUpdates{Password: p}); err != nil {
			t.Fatalf("Update sem trocar senha: %v", err)
		}
		if got := hashDoUsuario(t, pool, sellerID); got != hashNovo {
			t.Errorf("hash mudou sem password preenchido (esperado manter)")
		}
	}

	// 3) Usuario sem vinculo com a loja: ErrNotFound e nada e gravado.
	hashExterno := hashDoUsuario(t, pool, outsiderID)
	err = repo.Update(ctx, storeID, outsiderID, sd.StoreUserUpdates{Password: &nova})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("Update de usuario nao-vinculado: erro = %v, esperado ErrNotFound", err)
	}
	if got := hashDoUsuario(t, pool, outsiderID); got != hashExterno {
		t.Error("password_hash de usuario nao-vinculado foi alterado")
	}
}
