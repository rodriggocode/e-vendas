package stores

import (
	"context"

	"e-vendas/internal/domain/stores"
)

func (uc *StoreUseCase) GetStoreBySlug(ctx context.Context, slug string) (*stores.Store, error) {
	return uc.repo.GetStoreBySlug(ctx, slug)
}
