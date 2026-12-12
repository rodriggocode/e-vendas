package products

import "time"

// Product espelha a tabela products (migration 000007).
// Esgotado nao tem coluna: deriva de StockQuantity == 0.
type Product struct{
	ID string `json:"id"`
	StoreID string `json:"store_id"`
	CategoryID string `json:"category_id"`
	Name string `json:"name"`
	Description string `json:"description"`
	SKU string `json:"sku"`
	PriceCents int64 `json:"price_cents"`
	StockQuantity *int `json:"stock_quantity"`
	Active bool `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}


func(p *Product) SoldOut() bool{
	return p.StockQuantity != nil && *p.StockQuantity == 0
}