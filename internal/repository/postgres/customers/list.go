package customers

import (
	"context"

	"e-vendas/internal/domain/customers"
	"e-vendas/internal/repository/postgres"
)

func (repo *CustomerRepository) ListCustomers(ctx context.Context, storeID string) ([]customers.Customer, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT `+customerColumns+`
		FROM customers
		WHERE store_id = $1::uuid
		ORDER BY name ASC`, storeID)
	if err != nil {
		return nil, mapCustomerErr(ctx, "customers.list", err)
	}
	defer rows.Close()

	out := make([]customers.Customer, 0)
	for rows.Next() {
		c, err := scanCustomer(rows)
		if err != nil {
			return nil, postgres.ErroDB(ctx, "customers.list.scan", err)
		}
		out = append(out, *c)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "customers.list.rows", err)
	}
	return out, nil
}
