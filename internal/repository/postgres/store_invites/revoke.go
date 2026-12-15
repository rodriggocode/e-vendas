package storeinvites

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// RevokeStoreInvite cancela um convite pendente (status=revoked).
// Convite aceito nao volta atras; revogar de novo e validacao. So o
// criador (created_by) ou membro da loja aceita vinculada revoga:
// qualquer outro admin recebe ErrForbidden (403), sem tocar o convite.
func (repo *StoreInviteRepository) RevokeStoreInvite(ctx context.Context, adminID int, inviteID string) error {
	tag, err := repo.db.Exec(ctx, `
		UPDATE store_invites si SET status = 'revoked'
		WHERE si.id = $1::uuid AND si.status = 'pending'
		  AND (si.created_by = $2
		       OR EXISTS (SELECT 1 FROM store_users su
		                  WHERE su.store_id = si.accepted_store_id AND su.user_id = $2))`,
		inviteID, adminID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return &domain.ValidationError{Message: "id invalido"}
		}
		return postgres.ErroDB(ctx, "store_invites.revoke", err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}

	var status string
	var autorizado bool
	err = repo.db.QueryRow(ctx, `
		SELECT si.status,
		       (si.created_by = $2
		        OR EXISTS (SELECT 1 FROM store_users su
		                   WHERE su.store_id = si.accepted_store_id AND su.user_id = $2))
		FROM store_invites si WHERE si.id = $1::uuid`, inviteID, adminID).Scan(&status, &autorizado)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return &domain.ValidationError{Message: "id invalido"}
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return postgres.ErroDB(ctx, "store_invites.revoke.exists", err)
	}
	if !autorizado {
		return domain.ErrForbidden
	}
	return &domain.ValidationError{Message: "convite nao esta pendente"}
}
