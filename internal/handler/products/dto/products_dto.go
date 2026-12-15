package dto

import "e-vendas/internal/domain/products"

// ColorRequest e a cor cadastrada pelo lojista no produto (000023):
// nome + cor (hex) + foto daquela cor.
type ColorRequest struct {
	Name     string `json:"name"`
	Hex      string `json:"hex"`
	ImageURL string `json:"image_url"`
}

func (c ColorRequest) ToDomain() products.ProductColor {
	return products.ProductColor{Name: c.Name, Hex: c.Hex, ImageURL: c.ImageURL}
}

func ToDomainColors(in []ColorRequest) []products.ProductColor {
	if in == nil {
		return nil
	}
	out := make([]products.ProductColor, 0, len(in))
	for _, c := range in {
		out = append(out, c.ToDomain())
	}
	return out
}

type CreateProductRequest struct {
	CategoryID    string          `json:"category_id"`
	Name          string          `json:"name"`
	Description   string          `json:"description"`
	SKU           string          `json:"sku"`
	PriceCents    int64           `json:"price_cents"`
	StockQuantity *int            `json:"stock_quantity"`
	Images        []string        `json:"images"`
	Colors        []ColorRequest  `json:"colors"`
	Sizes         []string        `json:"sizes"`
}

type ListProductsResponse struct {
	Items   []products.Product `json:"items"`
	Page    int                `json:"page"`
	PerPage int                `json:"per_page"`
	Total   int                `json:"total"`
}

type UpdateProductRequest struct {
	CategoryID    string         `json:"category_id"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	SKU           string         `json:"sku"`
	PriceCents    int64          `json:"price_cents"`
	StockQuantity *int           `json:"stock_quantity"`
	Active        bool           `json:"active"`
	Images        []string       `json:"images"`
	Colors        []ColorRequest `json:"colors"`
	Sizes         []string       `json:"sizes"`
}
