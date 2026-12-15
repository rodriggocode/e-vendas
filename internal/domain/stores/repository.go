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
	ListByUser(ctx context.Context, userID int) ([]MemberStore, error)
	UpdateStore(ctx context.Context, storeID string, store *Store) error
	// UpdateStorePix grava so os dados de pagamento (Pix/instrucoes) da
	// loja; paymentInstructions nil mantem o valor atual.
	UpdateStorePix(ctx context.Context, storeID, pixKey, pixKeyType string, paymentInstructions *string) (*Store, error)
	DeleteStore(ctx context.Context, storeID string) error
	GetStoreByID(ctx context.Context, userID int, storeID string) (*Store, error)
	GetStoreBySlug(ctx context.Context, slug string) (*Store, error)
	// ListPublicStores lista as lojas ativas (visao publica); com
	// categoria preenchida, so lojas com produto ativo na categoria
	// (aceita slug ou nome da categoria, sem caixa/acento na comparacao
	// do slug; o nome casa por lower()).
	ListPublicStores(ctx context.Context, category string) ([]PublicStore, error)
}
