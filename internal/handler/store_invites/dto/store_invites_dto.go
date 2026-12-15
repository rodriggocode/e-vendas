package dto

// CreateStoreInviteRequest: dados opcionais do lojista convidado
// (preenchem o formulario do aceite) + validade em dias (padrao 7).
type CreateStoreInviteRequest struct {
	Name          string `json:"name"`
	Email         string `json:"email"`
	Phone         string `json:"phone"`
	ExpiresInDays int    `json:"expires_in_days"`
}

// AcceptStoreInviteRequest e o formulario publico do lojista com o
// link do convite: conta (usuario) + dados da loja. O que ficar vazio
// e preenchido com nome/e-mail/telefone guardados no convite.
type AcceptStoreInviteRequest struct {
	UserName         string `json:"user_name"`
	UserEmail        string `json:"user_email"`
	UserPhone        string `json:"user_phone"`
	Password         string `json:"password"`
	StoreName        string `json:"store_name"`
	StoreDescription string `json:"store_description"`
	StoreWhatsApp    string `json:"store_whatsapp"`
	StoreCity        string `json:"store_city"`
}
