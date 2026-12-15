package customers

import "time"

// Customer espelha a tabela customers (migrations 000009/000019):
// cliente DA LOJA (store_id), com vínculo opcional à conta de login
// (user_id nasce no primeiro pedido do cliente logado, não no cadastro).
type Customer struct {
	ID        string    `json:"id"`
	StoreID   string    `json:"store_id"`
	UserID    *int      `json:"user_id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	TaxID     string    `json:"tax_id"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
