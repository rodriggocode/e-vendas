package addresses

import "time"

type Address struct {
	ID            string    `json:"id"`
	CustomerID    string    `json:"customer_id"`
	Label         string    `json:"label"`
	RecipientName string    `json:"recipient_name"`
	AddressLine   string    `json:"address_line"`
	Number        string    `json:"number"`
	Complement    string    `json:"complement"`
	Neighborhood  string    `json:"neighborhood"`
	City          string    `json:"city"`
	State         string    `json:"state"`
	PostalCode    string    `json:"postal_code"`
	IsDefault     bool      `json:"is_default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
