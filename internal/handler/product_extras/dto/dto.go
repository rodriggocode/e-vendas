package dto

type CreateProductExtraRequest struct {
	Name       string `json:"name"`
	PriceCents int64  `json:"price_cents"`
	SortOrder  int    `json:"sort_order"`
}

type UpdateProductExtraRequest struct {
	Name       string `json:"name"`
	PriceCents int64  `json:"price_cents"`
	SortOrder  int    `json:"sort_order"`
	Active     bool   `json:"active"`
}
