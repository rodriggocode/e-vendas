package customers

import "time"

// Customer espelha a tabela customers (migrations 000009/000019/000026):
// cliente DA LOJA (store_id), com vínculo opcional à conta de login
// (user_id nasce no primeiro pedido do cliente logado, não no cadastro).
// CpfCnpj guarda so digitos: 11 do CPF ou 14 do CNPJ, quando informado.
type Customer struct {
	ID        string    `json:"id"`
	StoreID   string    `json:"store_id"`
	UserID    *int      `json:"user_id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	CpfCnpj   string    `json:"cpf_cnpj"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
