package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StoreRepository struct {
	db *pgxpool.Pool
}

func NewStoreRepository(db *pgxpool.Pool) *StoreRepository {
	return &StoreRepository{db: db}
}

// Membership devolve o papel do usuário na loja ("" quando não é membro) e
// se a loja existe. Erros de banco são sanitizados por erroDB (DEV-54).
func (repo *StoreRepository) Membership(ctx context.Context, userID int, storeID string) (role string, storeExists bool, err error) {
	var existe bool
	var papel pgtype.Text

	err = repo.db.QueryRow(ctx, `
		SELECT s.id IS NOT NULL, su.role
		FROM stores s
		LEFT JOIN store_users su ON su.store_id = s.id AND su.user_id = $2
		WHERE s.id = $1::uuid
	`, storeID, userID).Scan(&existe, &papel)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", false, nil
		}
		return "", false, erroDB(ctx, "stores.membership", err)
	}

	if papel.Valid {
		role = papel.String
	}
	return role, existe, nil
}
