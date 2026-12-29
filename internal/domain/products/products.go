package products

import "time"

// ProductColor espelha product_colors (migration 000023): cor cadastrada
// pelo lojista, com a foto DAQUELA cor (ImageURL vazia = foto padrao do
// produto). O cliente so escolhe entre as cores cadastradas.
type ProductColor struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name"`
	Hex       string `json:"hex,omitempty"`
	ImageURL  string `json:"image_url,omitempty"`
	SortOrder int    `json:"sort_order,omitempty"`
}

// ProductExtra e o adicional ativo do produto na visao publica do
// catalogo (product_extras, migration 000018): so id/nome/preco/
// ordem — o cliente monta o pedido com eles sem login.
type ProductExtra struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	PriceCents int64  `json:"price_cents"`
	SortOrder  int    `json:"sort_order"`
}

// Product espelha a tabela products (migration 000007).
// Esgotado nao tem coluna: deriva de StockQuantity == 0.
// Images/Colors/Sizes sao o cadastro do lojista (product_images e
// 000023); CategoryName/CategorySlug vem do JOIN com categories nas
// listagens (os tres ultimos + categoria sao omitempty: nao preenchidos
// nas respostas internas antigas).
type Product struct {
	ID            string         `json:"id"`
	StoreID       string         `json:"store_id"`
	CategoryID    string         `json:"category_id"`
	CategoryName  string         `json:"category_name,omitempty"`
	CategorySlug  string         `json:"category_slug,omitempty"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	SKU           string         `json:"sku"`
	PriceCents    int64          `json:"price_cents"`
	StockQuantity *int           `json:"stock_quantity"`
	Active        bool           `json:"active"`
	Images        []string       `json:"images,omitempty"`
	Colors        []ProductColor `json:"colors,omitempty"`
	Sizes         []string       `json:"sizes,omitempty"`
	// Extras sao os adicionais ativos (product_extras) ja resolvidos
	// na listagem publica; vazio/ausente nas respostas do lojista,
	// que le os adicionais pelo endpoint autenticado proprio.
	Extras    []ProductExtra `json:"extras,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	// TemReceita espelha products.tem_receita: a lojista marcou que o
	// produto exige foto de receita. O front usa essa flag (sem fallback
	// por categoria) para exigir/receber a receita no fluxo do pedido.
	TemReceita bool `json:"tem_receita"`
}

func (p *Product) SoldOut() bool {
	return p.StockQuantity != nil && *p.StockQuantity == 0
}
