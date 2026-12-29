package dto

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	// Lembrar = "manter conectado": token longo (7 dias) em vez de 6h.
	Lembrar bool `json:"lembrar"`
}

type FuncionarioLoginRequest struct {
	Codigo   string `json:"codigo"`
	Password string `json:"password"`
	Lembrar  bool   `json:"lembrar"`
}

type LoginResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatar_url,omitempty"`
	Token     string `json:"token_jwt"`
	// IsPlatformAdmin sinaliza a area admin da plataforma ao front.
	IsPlatformAdmin bool `json:"is_platform_admin"`
}
