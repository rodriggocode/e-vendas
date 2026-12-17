package dto

import "e-vendas/internal/domain/addresses"

type CreateAddressRequest struct {
	Label         string `json:"label"`
	RecipientName string `json:"recipient_name"`
	AddressLine   string `json:"address_line"`
	Number        string `json:"number"`
	Complement    string `json:"complement"`
	Neighborhood  string `json:"neighborhood"`
	City          string `json:"city"`
	State         string `json:"state"`
	PostalCode    string `json:"postal_code"`
	IsDefault     bool   `json:"is_default"`
}

type ListAddressesResponse struct {
	Items []addresses.Address `json:"items"`
}

type UpdateAddressRequest struct {
	Label         *string `json:"label"`
	RecipientName *string `json:"recipient_name"`
	AddressLine   *string `json:"address_line"`
	Number        *string `json:"number"`
	Complement    *string `json:"complement"`
	Neighborhood  *string `json:"neighborhood"`
	City          *string `json:"city"`
	State         *string `json:"state"`
	PostalCode    *string `json:"postal_code"`
	IsDefault     *bool   `json:"is_default"`
}
