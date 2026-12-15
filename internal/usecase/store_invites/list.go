package storeinvites

import (
	"context"

	"e-vendas/internal/domain/store_invites"
)

// ListStoreInvites lista so os convites do admin (created_by) ou de
// loja aceita em que ele e membro (mais novos primeiro).
func (uc *StoreInviteUseCase) ListStoreInvites(ctx context.Context, adminID int) ([]storeinvites.StoreInvite, error) {
	return uc.repo.ListStoreInvites(ctx, adminID)
}
