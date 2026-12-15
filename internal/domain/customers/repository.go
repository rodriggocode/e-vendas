package customers

import "context"

type Repository interface {
	CreateCustomer(ctx context.Context, storeID string, customer *Customer) error
}
