package storeinvites

import (
	"context"

	storeinvites "e-vendas/internal/domain/store_invites"
	"e-vendas/internal/repository/postgres"
)

// ListStoreInvites e a listagem do admin (mais novos primeiro), restrita
// aos convites criados por ele ou aceitos em loja da qual ele e membro;
// token_hash nunca volta na resposta (json:"-" no dominio).
func (repo *StoreInviteRepository) ListStoreInvites(ctx context.Context, adminID int) ([]storeinvites.StoreInvite, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT `+inviteColumns+`
		FROM store_invites si
		WHERE si.created_by = $1
		   OR EXISTS (SELECT 1 FROM store_users su
		              WHERE su.store_id = si.accepted_store_id AND su.user_id = $1)
		ORDER BY si.created_at DESC`, adminID)
	if err != nil {
		return nil, mapInviteErr(ctx, "store_invites.list", err)
	}
	defer rows.Close()

	out := make([]storeinvites.StoreInvite, 0)
	for rows.Next() {
		inv, err := scanStoreInvite(rows)
		if err != nil {
			return nil, postgres.ErroDB(ctx, "store_invites.list.scan", err)
		}
		out = append(out, *inv)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "store_invites.list.rows", err)
	}
	return out, nil
}
