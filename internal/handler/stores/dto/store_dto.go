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
	LogoURL                string   `json:"logo_url"`
	AcceptsPickup          bool     `json:"accepts_pickup"`
	AcceptsDelivery        bool     `json:"accepts_delivery"`
	AcceptedPaymentMethods []string `json:"accepted_payment_methods"`
	// PixKey/PixKeyType seguem no update generico por compatibilidade
	// com o front atual ("Minha loja" envia tudo junto); o caminho
	// novo e o endpoint dedicado PUT /stores/{id}/pix. Ambos sao
	// owner-only e validados por normalizePixKey.
	PixKey     string `json:"pix_key"`
	PixKeyType string `json:"pix_key_type"`
}

// PauseStoreRequest e o payload do switch "loja aberta/fechada"
// (PUT /stores/{store_id}/pause). Paused e ponteiro para distinguir
// ausencia (422) de false explicito (reabrir a loja).
type PauseStoreRequest struct {
	Paused *bool `json:"paused"`
}

// StoreStatusRequest e o payload da aprovacao do admin
// (PATCH /admin/stores/{store_id}/status). RejectionReason so e
// exigido (e gravado) quando status=rejected.
type StoreStatusRequest struct {
	Status          string `json:"status"`
	RejectionReason string `json:"rejection_reason"`
}

// PixUpdateRequest e o payload do endpoint dedicado de pagamento
// (PUT /stores/{store_id}/pix). PaymentInstructions e ponteiro:
// ausente = mantem o atual; "" = limpa.
type PixUpdateRequest struct {
	PixKey              string  `json:"pix_key"`
	PixKeyType          string  `json:"pix_key_type"`
	PaymentInstructions *string `json:"payment_instructions"`
}
