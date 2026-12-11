package stores

import "context"


func(uc *StoreUseCase) DeleteStore(ctx context.Context, storeID string) error{
	return uc.repo.DeleteStore(ctx, storeID)
}
