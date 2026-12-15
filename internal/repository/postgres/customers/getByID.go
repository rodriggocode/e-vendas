package customers

import (
	"context"

	"e-vendas/internal/domain/customers"
)

func (repo *CustomerRepository) GetCustomerByID(ctx context.Context, storeID, customerID string) (*customers.Customer, error) {
	c, err := scanCustomer(repo.db.QueryRow(ctx,
		`SELECT `+customerColumns+` FROM customers WHERE id = $1::uuid AND store_id = $2::uuid`,
		customerID, storeID))
	if err != nil {
		return nil, mapCustomerErr(ctx, "customers.get_by_id", err)
	}
	return c, nil
}
