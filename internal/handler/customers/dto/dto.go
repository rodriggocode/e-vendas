package dto

type CreateCustomerRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
	TaxID string `json:"tax_id"`
}

type UpdateCustomerRequest struct {
	Name   string `json:"name"`
	Phone  string `json:"phone"`
	Email  string `json:"email"`
	TaxID  string `json:"tax_id"`
	Active bool   `json:"active"`
}
