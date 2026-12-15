package customers

import "context"

type Repository interface {
	CreateCustomer(ctx context.Context, storeID string, customer *Customer) error
	ListCustomers(ctx context.Context, storeID string) ([]Customer, error)
	GetCustomerByID(ctx context.Context, storeID, customerID string) (*Customer, error)
	UpdateCustomer(ctx context.Context, storeID, customerID string, customer *Customer) error
	DeactivateCustomer(ctx context.Context, storeID, customerID string) error
}
