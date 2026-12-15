package storeinvites

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_invites"
	"github.com/jackc/pgx/v5"
)

// GetStoreInviteByTokenHash busca o convite pelo hash do token (o
// aceite confere status/expiracao aqui e de novo, travado, na
// transacao de criacao).
func (repo *StoreInviteRepository) GetStoreInviteByTokenHash(ctx context.Context, tokenHash string) (*storeinvites.StoreInvite, error) {
	invite, err := scanStoreInvite(repo.db.QueryRow(ctx, `
		SELECT `+inviteColumns+`
		FROM store_invites
		WHERE token_hash = $1`, tokenHash))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, mapInviteErr(ctx, "store_invites.get_by_token", err)
	}
	return invite, nil
}
