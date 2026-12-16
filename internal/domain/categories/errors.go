package categories

import "errors"

// Erros especificos da exclusao de categoria: o handler traduz cada um
// para um 409 com mensagem propria (o front exibe a mensagem ao admin).
var (
	// ErrCategoryHasProducts: produtos apontam para a categoria
	// (products.category_id e ON DELETE RESTRICT).
	ErrCategoryHasProducts = errors.New("categoria possui produtos")
	// ErrCategoryHasSubcategories: ha categorias filhas (o FK e
	// ON DELETE SET NULL, mas apagar a pai deixaria as filhas orfas
	// na raiz sem o admin perceber).
	ErrCategoryHasSubcategories = errors.New("categoria possui subcategorias")
)
