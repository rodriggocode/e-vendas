package stores

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
)

func (repo *StoreRepository) GetStoreBySlug(ctx context.Context, slug string) (*stores.Store, error) {
	store, err := scanStore(repo.db.QueryRow(ctx,
		`SELECT `+storeColumns+` FROM stores WHERE slug = $1 AND status = $2`,
		slug, string(stores.StoreStatusActive)))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, postgres.ErroDB(ctx, "stores.get_by_slug", err)
	}
	return store, nil
}
