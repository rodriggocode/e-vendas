package products

import "context"


type Repository interface{
	CreateProduct(ctx context.Context, storeID string, product *Product) error
	ListProducts(ctx context.Context, storeID string, page, perPage int, search string) ([]Product, int, error)
	GetProductByID(ctx context.Context, storeID, productID string)(*Product, error)
	UpdateProduct(ctx context.Context, storeID string, productID string, product *Product) error
	DeleteProduct(ctx context.Context, storeID, productID string) error

	// ListPublicProductsByStoreSlug e o catalogo publico da loja: so
	// loja ativa (pelo slug) e produtos/categorias ativos, com imagens,
	// cores, tamanhos e nome/slug da categoria.
	ListPublicProductsByStoreSlug(ctx context.Context, slug string, page, perPage int) ([]Product, int, error)

}