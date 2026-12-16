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

// UpdateStoreStatus muda a situacao da loja (fluxo de aprovacao do
// admin): grava rejection_reason somente quando o novo status e
// rejected; nos demais, limpa o motivo anterior. Devolve a loja.
func (repo *StoreRepository) UpdateStoreStatus(ctx context.Context, storeID string, status stores.StoreStatus, rejectionReason string) (*stores.Store, error) {
	store, err := scanStore(repo.db.QueryRow(ctx, `
		UPDATE stores SET
			status = $2::text,
			rejection_reason = CASE WHEN $2::text = 'rejected' THEN NULLIF($3::text, '') ELSE NULL END
		WHERE id = $1::uuid
		RETURNING `+storeColumns, storeID, string(status), rejectionReason))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return nil, &domain.ValidationError{Message: "store_id invalido"}
		}
		if errors.As(err, &pgErr) && pgErr.Code == "22001" {
			return nil, &domain.ValidationError{Message: "algum campo excede o tamanho permitido"}
		}
		return nil, postgres.ErroDB(ctx, "stores.update_status", err)
	}
	return store, nil
}
