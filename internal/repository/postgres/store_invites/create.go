package storeinvites

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	storeinvites "e-vendas/internal/domain/store_invites"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StoreInviteRepository struct {
	db *pgxpool.Pool
}

func NewStoreInviteRepository(db *pgxpool.Pool) *StoreInviteRepository {
	return &StoreInviteRepository{db: db}
}

const inviteColumns = `id, token_hash,
	COALESCE(email, ''), COALESCE(name, ''), COALESCE(phone, ''),
	status, expires_at, accepted_store_id, accepted_user_id,
	created_by, created_at, updated_at`

type inviteScanner interface {
	Scan(dest ...any) error
}

func scanStoreInvite(s inviteScanner) (*storeinvites.StoreInvite, error) {
	inv := &storeinvites.StoreInvite{}
	var acceptedStore pgtype.UUID
	var acceptedUser pgtype.Int4
	err := s.Scan(&inv.ID, &inv.TokenHash,
		&inv.Email, &inv.Name, &inv.Phone,
		&inv.Status, &inv.ExpiresAt, &acceptedStore, &acceptedUser,
		&inv.CreatedBy, &inv.CreatedAt, &inv.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if acceptedStore.Valid {
		v := acceptedStore.String()
		inv.AcceptedStoreID = &v
	}
	if acceptedUser.Valid {
		v := int(acceptedUser.Int32)
		inv.AcceptedUserID = &v
	}
	return inv, nil
}

// mapInviteErr: token duplicado (colisao de hash) vira conflito; admin
// inexistente (FK) vira not found; CHECK violado (par aceite/status)
// vira validacao. Nada de vazar erro cru do banco.
func mapInviteErr(ctx context.Context, op string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			return domain.ErrNotFound
		case "23514":
			return &domain.ValidationError{Message: "convite invalido"}
		case "22001":
			return &domain.ValidationError{Message: "algum campo excede o tamanho permitido"}
		case "22P02":
			return &domain.ValidationError{Message: "id invalido"}
		}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return postgres.ErroDB(ctx, op, err)
}

func (repo *StoreInviteRepository) CreateStoreInvite(ctx context.Context, invite *storeinvites.StoreInvite) error {
	created, err := scanStoreInvite(repo.db.QueryRow(ctx, `
		INSERT INTO store_invites (token_hash, email, name, phone, expires_at, created_by)
		VALUES ($1, NULLIF($2, ''), NULLIF($3, ''), NULLIF($4, ''), $5, $6)
		RETURNING `+inviteColumns, invite.TokenHash,
		invite.Email, invite.Name, invite.Phone,
		invite.ExpiresAt, invite.CreatedBy))
	if err != nil {
		return mapInviteErr(ctx, "store_invites.create", err)
	}
	*invite = *created
	return nil
}
