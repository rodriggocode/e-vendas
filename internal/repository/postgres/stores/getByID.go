package stores

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
)

func (repo *StoreRepository) GetStoreByID(ctx context.Context, userID int, storeID string) (*stores.Store, error) {
	// Defesa em profundidade (BOLA): mesmo com o RequireStoreMember na
	// rota, o repositorio so devolve a loja para membro/dono dela.
	// Nao-membro de loja existente recebe ErrForbidden (403); loja
	// inexistente continua ErrNotFound (404).
	var role string
	err := repo.db.QueryRow(ctx, `
		SELECT su.role
		FROM stores s
		JOIN store_users su ON su.store_id = s.id
		WHERE s.id = $1::uuid AND su.user_id = $2`, storeID, userID).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		var exists bool
		if err := repo.db.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM stores WHERE id = $1::uuid)`, storeID).Scan(&exists); err != nil {
			return nil, postgres.ErroDB(ctx, "stores.get_by_id.membership", err)
		}
		if exists {
			return nil, domain.ErrForbidden
		}
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, postgres.ErroDB(ctx, "stores.get_by_id.membership", err)
	}

	store, err := scanStore(repo.db.QueryRow(ctx,
		`SELECT `+storeColumns+` FROM stores WHERE id = $1::uuid`, storeID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, postgres.ErroDB(ctx, "stores.get_by_id", err)
	}
	return store, nil
}
