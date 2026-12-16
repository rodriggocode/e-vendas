package dto

type CreateCustomerRequest struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	CpfCnpj string `json:"cpf_cnpj"`
}

type UpdateCustomerRequest struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	CpfCnpj string `json:"cpf_cnpj"`
	Active  bool   `json:"active"`
}
