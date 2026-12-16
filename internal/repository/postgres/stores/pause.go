package stores

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// UpdateStorePaused liga/desliga a pausa da loja e devolve a loja
// atualizada. O papel (owner) e validado no handler via
// RequireStoreMember; aqui e um UPDATE so. Pausa MANUAL (dono ou
// admin) sempre zera paused_by_system: manual vence o automatico.
func (repo *StoreRepository) UpdateStorePaused(ctx context.Context, storeID string, paused bool) (*stores.Store, error) {
	store, err := scanStore(repo.db.QueryRow(ctx, `
		UPDATE stores SET paused = $2, paused_by_system = FALSE WHERE id = $1::uuid
		RETURNING `+storeColumns, storeID, paused))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return nil, &domain.ValidationError{Message: "store_id invalido"}
		}
		return nil, postgres.ErroDB(ctx, "stores.pause", err)
	}
	return store, nil
}
