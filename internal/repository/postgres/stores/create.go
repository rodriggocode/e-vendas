package stores

import (
	"context"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/domain"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/pgconn"
	"e-vendas/internal/repository/postgres"
)



type StoreRepository struct {
	db *pgxpool.Pool
}

func NewStoreRepository(db *pgxpool.Pool) *StoreRepository{
	return &StoreRepository{
		db:db,
	}
}


// Membership devolve o papel do usuário na loja ("" quando não é membro) e
// se a loja existe. Erros de banco são sanitizados por erroDB (DEV-54).
func (repo *StoreRepository) Membership(ctx context.Context, userID int, storeID string) (role string, storeExists bool, err error){
	var existe bool 
	var papel pgtype.Text
	
	err = repo.db.QueryRow(ctx, `SELECT s.id IS NOT NULL, su.role FROM stores s LEFT JOIN store_users su ON su.store_id = s.id AND su.user_id = $2 WHERE s.id = $1::uuid`, storeID, userID).Scan(&existe, &papel)
	
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows){
			return "", false, nil
		}
		
		return "", false, postgres.ErroDB(ctx, "stores.membership", err)
	}
	
	if papel.Valid{
		role = papel.String
	}
	
	return role, existe, nil
}

const maxSlugTentativas = 50



// Create insere a loja (pending) e o dono em store_users na mesma transação.
// ON CONFLICT DO NOTHING no slug: a transação não aborta na colisão,
// então dá para tentar -2, -3... dentro dela.
func (repo *StoreRepository) CreateStore(ctx context.Context, ownerID int, store *stores.Store) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return postgres.ErroDB(ctx, "stores.create.begin", err)
	}
	defer tx.Rollback(ctx)

	base := store.Slug
	criada := false

	for i := 1; i <= maxSlugTentativas; i++ {
		slug := base
		if i > 1 {
			slug = fmt.Sprintf("%s-%d", base, i)
		}

		var status string
		err = tx.QueryRow(ctx, `
			INSERT INTO stores (name, slug, description, whatsapp, city, state, status,
			                    accepts_pickup, accepts_delivery, accepted_payment_methods)
			VALUES ($1, $2, NULLIF($3, ''), $4, $5, $6, $7, $8, $9, $10)
			ON CONFLICT (slug) DO NOTHING
			RETURNING id, status, created_at, updated_at
		`, store.Name, slug, store.Description, store.WhatsApp, store.City, store.State,
			string(stores.StoreStatusPending), store.AcceptsPickup, store.AcceptsDelivery,
			store.AcceptedPaymentMethods,
		).Scan(&store.ID, &status, &store.CreatedAt, &store.UpdatedAt)

		if errors.Is(err, pgx.ErrNoRows) {
			continue // slug ocupado, tenta o próximo sufixo
		}
		if err != nil {
			return mapErr(ctx, "stores.create.insert", err)
		}

		store.Slug = slug
		store.Status = stores.StoreStatus(status)
		criada = true
		break
	}

	if !criada {
		return domain.ErrConflict
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO store_users (store_id, user_id, role) VALUES ($1::uuid, $2, $3)
	`, store.ID, ownerID, stores.StoreRoleOwner); err != nil {
		return mapErr(ctx, "stores.create.owner", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return postgres.ErroDB(ctx, "stores.create.commit", err)
	}
	return nil
}

func mapErr(ctx context.Context, op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22001" {
		return &domain.ValidationError{Message: "algum campo excede o tamanho permitido"}
	}
	return postgres.ErroDB(ctx, op, err)
}