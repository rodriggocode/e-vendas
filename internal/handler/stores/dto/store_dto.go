package dto

type CreateStoreRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	WhatsApp    string `json:"whatsapp"`
	City        string `json:"city"`
}

type UpdateStoreRequest struct {
	Name                   string   `json:"name"`
	Description            string   `json:"description"`
	WhatsApp               string   `json:"whatsapp"`
	AddressLine            string   `json:"address_line"`
	Neighborhood           string   `json:"neighborhood"`
	City                   string   `json:"city"`
	AcceptsPickup          bool     `json:"accepts_pickup"`
	AcceptsDelivery        bool     `json:"accepts_delivery"`
	AcceptedPaymentMethods []string `json:"accepted_payment_methods"`
}
