package store_users

import "time"

// StoreUser espelha o vinculo de um usuario a uma loja (tabela store_users),
// acrescido dos dados do usuario (tabela users) para listagem/relatorio.
type StoreUser struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	StoreID   string    `json:"store_id"`
	Role      string    `json:"role"` // owner | staff | seller
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SalesReportItem agrega vendas de um vendedor em um período.
type SalesReportItem struct {
	UserID     int       `json:"user_id"`
	Name       string    `json:"name"`
	Period     string    `json:"period"` // ex: 2026-12 ou 2026-12-18
	TotalCents int64     `json:"total_cents"`
	Count      int       `json:"count"`
	From       time.Time `json:"from"`
	To         time.Time `json:"to"`
}
