package addresses

import "context"

type Repository interface {
	CreateAddress(ctx context.Context, a *Address) error
	ListAddressesByCustomer(ctx context.Context, customerID string) ([]Address, error)
	UpdateAddress(ctx context.Context, a *Address, setLabel, setRecipientName, setAddressLine, setNumber, setComplement, setNeighborhood, setCity, setState, setPostalCode, setIsDefault bool) (*Address, error)
	DeleteAddress(ctx context.Context, customerID, addressID string) error
	GetAddress(ctx context.Context, customerID, addressID string) (*Address, error)
}
