package stores

import "context"

// MemberStore é a loja vista pelo usuário logado, com o papel dele.
type MemberStore struct {
	Store
	Role string `json:"role"`
}

type Repository interface {
	// Create insere a loja (pending) e o dono em store_users na mesma transação.
	// store.Slug entra como base e volta com o slug final.
	CreateStore(ctx context.Context, ownerID int, store *Store) error 
	ListByUser(ctx context.Context, userID int)([]MemberStore, error)
	UpdateStore(ctx context.Context, storeID string, store *Store) error
	DeleteStore(ctx context.Context, storeID string) error
	GetStoreByID(ctx context.Context, storeID string) (*Store, error)
}