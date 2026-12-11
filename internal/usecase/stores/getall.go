package stores

import (
	"context"

	"e-vendas/internal/domain/stores"
)

func (uc *StoreUseCase) ListByUser(ctx context.Context, userID int) ([]stores.MemberStore, error) {
	return uc.repo.ListByUser(ctx, userID)
}
