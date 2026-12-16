package customers

import (
	"context"

	"e-vendas/internal/domain/customers"
)

func (repo *CustomerRepository) UpdateCustomer(ctx context.Context, storeID, customerID string, customer *customers.Customer) error {
	updated, err := scanCustomer(repo.db.QueryRow(ctx, `
		UPDATE customers SET
			name = $3, phone = NULLIF($4, ''), email = NULLIF($5, ''), cpf_cnpj = NULLIF($6, ''), active = $7
		WHERE id = $1::uuid AND store_id = $2::uuid
		RETURNING `+customerColumns,
		customerID, storeID, customer.Name, customer.Phone, customer.Email, customer.CpfCnpj, customer.Active))
	if err != nil {
		return mapCustomerErr(ctx, "customers.update", err)
	}
	*customer = *updated
	return nil
}
