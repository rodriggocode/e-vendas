package stores

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// AdminDeleteStore apaga a loja a pedido do admin (ex.: lojista que
// nao pagou a plataforma). Loja COM pedidos nunca e apagada
// (ErrConflict): pedido e historico financeiro, e nesses casos o
// admin suspende/pausa em vez de excluir. Sem pedidos, a transacao
// remove convites aceitos (desvincula), clientes, produtos (com
// imagens/cores/tamanhos/adicionais em cascata) e por fim a loja
// (store_users e nao cai em cascata). As fotos em disco sao removidas
// pelo usecase depois do commit.
func (repo *StoreRepository) AdminDeleteStore(ctx context.Context, storeID string) error {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return postgres.ErroDB(ctx, "stores.admin_delete.begin", err)
	}
	defer tx.Rollback(ctx)

	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM stores WHERE id = $1::uuid)`, storeID).Scan(&exists); err != nil {
		return mapAdminDeleteErr(ctx, err)
	}
	if !exists {
		return domain.ErrNotFound
	}

	var hasOrders bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM orders WHERE store_id = $1::uuid)`, storeID).Scan(&hasOrders); err != nil {
		return postgres.ErroDB(ctx, "stores.admin_delete.has_orders", err)
	}
	if hasOrders {
		return domain.ErrConflict
	}

	stmts := []string{
		`UPDATE store_invites SET accepted_store_id = NULL WHERE accepted_store_id = $1::uuid`,
		`DELETE FROM customers WHERE store_id = $1::uuid`,
		`DELETE FROM products WHERE store_id = $1::uuid`,
		`DELETE FROM stores WHERE id = $1::uuid`,
	}
	for i, stmt := range stmts {
		if _, err := tx.Exec(ctx, stmt, storeID); err != nil {
			return mapAdminDeleteErr(ctx, err, i)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return postgres.ErroDB(ctx, "stores.admin_delete.commit", err)
	}
	return nil
}

func mapAdminDeleteErr(ctx context.Context, err error, _ ...int) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		return &domain.ValidationError{Message: "store_id invalido"}
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return postgres.ErroDB(ctx, "stores.admin_delete", err)
}
