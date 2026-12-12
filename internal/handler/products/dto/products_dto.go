package dto

import "e-vendas/internal/domain/products"


type CreateProductRequest struct{
	CategoryID string `json:"category_id"`
	Name string `json:"name"`
	Description string `json:"description"`
	SKU string `json:"sku"`
	PriceCents int64 `json:"price_cents"`
	StockQuantity *int `json:"stock_quantity"`
}

type ListProductsResponse struct {
	Items   []products.Product `json:"items"`
	Page    int                `json:"page"`
	PerPage int                `json:"per_page"`
	Total   int                `json:"total"`
}


type UpdateProductRequest struct{
	CategoryID string `json:"category_id"`
	Name string `json:"name"`
	Description string `json:"description"`
	SKU string `json:"sku"`
	PriceCents int64 `json:"price_cents"`
	StockQuantity *int `json:"stock_quantity"`
	Active bool `json:"active"`
}