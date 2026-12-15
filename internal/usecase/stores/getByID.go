package stores

import (
	"context"
	"e-vendas/internal/domain/stores"
)



func(uc *StoreUseCase)GetStoreByID(ctx context.Context, userID int, storeID string) (*stores.Store, error){
	return uc.repo.GetStoreByID(ctx, userID, storeID)
}