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
	GetStoreByID(ctx context.Context, userID int, storeID string) (*Store, error)
	// GetStoreByIDPublic busca uma loja ativa pelo ID sem exigir vínculo
	// com o usuário. É usado apenas onde o checkout precisa gerar o QR
	// Pix; o handler público não expõe a chave em texto na resposta.
	GetStoreByIDPublic(ctx context.Context, storeID string) (*Store, error)
	GetStoreBySlug(ctx context.Context, slug string) (*Store, error)
	// UpdateStorePaused liga/desliga a pausa da loja (switch "loja
	// aberta/fechada" do painel); devolve a loja atualizada.
	UpdateStorePaused(ctx context.Context, storeID string, paused bool) (*Store, error)
	// UpdateStoreStatus muda o status da loja (fluxo de aprovacao do
	// admin: pending -> active/suspended/rejected) e grava o motivo
	// quando status=rejected; devolve a loja atualizada.
	UpdateStoreStatus(ctx context.Context, storeID string, status StoreStatus, rejectionReason string) (*Store, error)
	// AdminDeleteStore apaga a loja a pedido do admin (ex.: lojista
	// que nao pagou): falha com ErrConflict se a loja tiver pedidos
	// (historico financeiro nunca some); sem pedidos, apaga produtos,
	// clientes e vinculos na mesma transacao.
	AdminDeleteStore(ctx context.Context, storeID string) error
	// ListStoresForAdmin lista lojas para o painel do admin (com
	// product_count e order_count); status vazio lista todas,
	// preenchido filtra por situacao.
	ListStoresForAdmin(ctx context.Context, status string) ([]AdminStore, error)
	// ListPublicStores lista as lojas ativas (visao publica); com
	// categoria preenchida, so lojas com produto ativo na categoria
	// (aceita slug ou nome da categoria, sem caixa/acento na comparacao
	// do slug; o nome casa por lower()).
	ListPublicStores(ctx context.Context, category string) ([]PublicStore, error)
}
