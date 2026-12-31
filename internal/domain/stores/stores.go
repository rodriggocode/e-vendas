package stores

import (
	"encoding/json"
	"strings"
	"time"
)

// StoreStatus é a situação da loja (coluna stores.status).
type StoreStatus string

const (
	StoreStatusPending   StoreStatus = "pending"
	StoreStatusActive    StoreStatus = "active"
	StoreStatusSuspended StoreStatus = "suspended"
	StoreStatusRejected  StoreStatus = "rejected"
)

// Papéis do vínculo usuário-loja (tabela store_users).
const (
	StoreRoleOwner = "owner"
	StoreRoleStaff = "staff"
	StoreRoleSeller = "seller"
)

// Tipos de chave Pix da loja (coluna stores.pix_key_type, migration 000027):
// os 5 formatos que uma chave Pix pode ter. CPF e CNPJ separados porque a
// chave e digitada/valida como uma coisa ou outra.
const (
	PixKeyTypeCPF    = "cpf"
	PixKeyTypeCNPJ   = "cnpj"
	PixKeyTypeEmail  = "email"
	PixKeyTypePhone  = "phone"
	PixKeyTypeRandom = "random"
)

// Store espelha a tabela stores (migration 000004).
// ID é UUID (string); valores monetários ficam em centavos.
type Store struct {
	ID                     string          `json:"id"`
	Name                   string          `json:"name"`
	Slug                   string          `json:"slug"`
	Description            string          `json:"description"`
	WhatsApp               string          `json:"whatsapp"`
	AddressLine            string          `json:"address_line"`
	Neighborhood           string          `json:"neighborhood"`
	City                   string          `json:"city"`
	State                  string          `json:"state"`
	LogoURL                string          `json:"logo_url"`
	OpeningHours           json.RawMessage `json:"opening_hours"`
	AcceptsPickup          bool            `json:"accepts_pickup"`
	AcceptsDelivery        bool            `json:"accepts_delivery"`
	DeliveryFeeCents       int64           `json:"delivery_fee_cents"`
	MinOrderCents          int64           `json:"min_order_cents"`
	PrepTimeMin            *int            `json:"prep_time_min"`
	DeliveryTimeMin        *int            `json:"delivery_time_min"`
	PixKey                 string          `json:"pix_key,omitempty"`
	PixKeyType             string          `json:"pix_key_type,omitempty"`
	PaymentInstructions    string          `json:"payment_instructions,omitempty"`
	AcceptedPaymentMethods []string        `json:"accepted_payment_methods"`
	Status                 StoreStatus     `json:"status"`
	RejectionReason        string          `json:"rejection_reason"`
	Paused                 bool            `json:"paused"`
	MPClientID             string          `json:"mp_client_id,omitempty"`
	MPClientSecret         string          `json:"mp_client_secret,omitempty"`
	MPAccessToken          string          `json:"mp_access_token,omitempty"`
	MPPreferenceID         string          `json:"mp_preference_id,omitempty"`
	MPOnboardingStatus     string          `json:"mp_onboarding_status,omitempty"`
	CreatedAt              time.Time       `json:"created_at"`
	UpdatedAt              time.Time       `json:"updated_at"`
}

// AdminStore e a loja na visao do admin da plataforma (GET
// /api/v1/admin/stores): os campos da loja mais o tamanho da operacao
// (quantos produtos e pedidos ela ja tem). So sai nesta rota — a Store
// comum nao carrega contagem.
type AdminStore struct {
	Store
	ProductCount int64 `json:"product_count"`
	OrderCount   int64 `json:"order_count"`
	// PausedBySystem marca a pausa automatica por falta de pagamento
	// (o painel admin mostra o motivo distinto da pausa manual).
	PausedBySystem bool `json:"paused_by_system"`
}

// PublicStore é a visao publica da loja (sem auth): so o que o cliente
// precisa para navegar e comprar. PixKey, instrucoes de pagamento,
// motivo de rejeicao e endereco completo NUNCA saem aqui.
type PublicStore struct {
	ID                     string   `json:"id"`
	Name                   string   `json:"name"`
	Slug                   string   `json:"slug"`
	Description            string   `json:"description"`
	WhatsApp               string   `json:"whatsapp"`
	LogoURL                string   `json:"logo_url"`
	City                   string   `json:"city"`
	State                  string   `json:"state"`
	AcceptsPickup          bool     `json:"accepts_pickup"`
	AcceptsDelivery        bool     `json:"accepts_delivery"`
	DeliveryFeeCents       int64    `json:"delivery_fee_cents"`
	AcceptedPaymentMethods []string `json:"accepted_payment_methods"`
	// Paused avisa o cliente "loja fechada" sem precisar de login: a
	// criação de pedido já é recusada no backend quando paused=true.
	Paused bool `json:"paused"`
}

// Public projeta a loja na visao publica.
func (s *Store) Public() PublicStore {
	return PublicStore{
		ID: s.ID, Name: s.Name, Slug: s.Slug, Description: s.Description,
		WhatsApp: s.WhatsApp, LogoURL: s.LogoURL, City: s.City, State: s.State,
		AcceptsPickup: s.AcceptsPickup, AcceptsDelivery: s.AcceptsDelivery,
		DeliveryFeeCents:       s.DeliveryFeeCents,
		AcceptedPaymentMethods: s.AcceptedPaymentMethods,
		Paused:                 s.Paused,
	}
}

// StoreMember é o vínculo do usuário com a loja (tabela store_users).
type StoreMember struct {
	StoreID   string    `json:"store_id"`
	UserID    int       `json:"user_id"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

var slugAccents = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"í", "i", "ì", "i", "î", "i", "ï", "i",
	"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u",
	"ç", "c", "ñ", "n", "ý", "y", "ÿ", "y",
)

// Slugify gera o endereço da loja a partir do nome:
// "Lanches da Rita!" -> "lanches-da-rita". Sem unicidade aqui —
// quem garante slug livre é o repositório/usecase.
func Slugify(name string) string {
	normalized := slugAccents.Replace(strings.ToLower(strings.TrimSpace(name)))

	var b strings.Builder
	hyphen := false
	for _, r := range normalized {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			hyphen = false
			continue
		}
		if b.Len() > 0 && !hyphen {
			b.WriteByte('-')
			hyphen = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
