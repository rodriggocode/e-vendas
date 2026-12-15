package storeinvites

import "time"

// Status do convite (CHECK da migration 000028). Expiracao nao e
// status gravado: e expires_at no passado, conferido no accept.
const (
	StatusPending  = "pending"
	StatusAccepted = "accepted"
	StatusRevoked  = "revoked"
)

// StoreInvite espelha a tabela store_invites (migration 000028).
// TokenHash e o SHA-256 (hex) do token puro: nunca volta na API
// (json:"-") — o token puro aparece uma vez, na resposta do create.
type StoreInvite struct {
	ID              string    `json:"id"`
	TokenHash       string    `json:"-"`
	Email           string    `json:"email"`
	Name            string    `json:"name"`
	Phone           string    `json:"phone"`
	Status          string    `json:"status"`
	ExpiresAt       time.Time `json:"expires_at"`
	AcceptedStoreID *string   `json:"accepted_store_id"`
	AcceptedUserID  *int      `json:"accepted_user_id"`
	CreatedBy       int       `json:"created_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
