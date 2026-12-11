package stores

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/repository/postgres"
	"errors"
	"context"
	"github.com/jackc/pgx/v5/pgconn"
)





func(repo *StoreRepository)DeleteStore(ctx context.Context, storeID string) error{

	tag, err := repo.db.Exec(ctx, `DELETE FROM stores WHERE	id = $1::uuid`, storeID)
	
	if err != nil{
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503"{
			// FK violation: loja tem produto/pedido e não pode sumir.
			return domain.ErrConflict
		}
		
		return postgres.ErroDB(ctx, "store.delete", err)
	}
	
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	
	return nil
}