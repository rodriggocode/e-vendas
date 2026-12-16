package admin

import (
	"context"

	"e-vendas/internal/domain/admin"
	"e-vendas/internal/repository/postgres"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AdminRepository struct {
	db *pgxpool.Pool
}

func NewAdminRepository(db *pgxpool.Pool) *AdminRepository {
	return &AdminRepository{db: db}
}

// GetOverview conta tudo numa query so (subqueries de count por tabela),
// para a tela de Visao geral nao precisar varrer lojas/categorias no
// cliente. Total de usuarios = todas as contas; total de produtos e
// pedidos = todas as linhas, ativas ou nao.
func (repo *AdminRepository) GetOverview(ctx context.Context) (*admin.Overview, error) {
	o := &admin.Overview{}
	err := repo.db.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FILTER (WHERE status = 'pending')   FROM stores),
			(SELECT count(*) FILTER (WHERE status = 'active')    FROM stores),
			(SELECT count(*) FILTER (WHERE status = 'suspended') FROM stores),
			(SELECT count(*) FILTER (WHERE status = 'rejected')  FROM stores),
			(SELECT count(*) FROM stores),
			(SELECT count(*) FILTER (WHERE active) FROM categories),
			(SELECT count(*) FROM categories),
			(SELECT count(*) FROM products),
			(SELECT count(*) FROM orders),
			(SELECT count(*) FROM users)`).Scan(
		&o.Stores.Pending, &o.Stores.Active, &o.Stores.Suspended,
		&o.Stores.Rejected, &o.Stores.Total,
		&o.Categories.Active, &o.Categories.Total,
		&o.Products.Total, &o.Orders.Total, &o.Users.Total)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "admin.overview", err)
	}
	return o, nil
}
