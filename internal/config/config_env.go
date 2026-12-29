package config

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
	SecretKey   []byte

	// Rate limit de POST /api/v1/auth/register (S1).
	RateLimitIPPerMin    int
	RateLimitIPBurst     int
	RateLimitEmailPerMin int
	RateLimitEmailBurst  int

	// CORS fail-closed e proxies confiáveis para X-Forwarded-For.
	CORSOrigins    []string
	TrustedProxies []string

	// Resend (e-mail transacional de recuperação de senha) e URL do front
	// para montar o link de reset. Sem RESEND_KEY o envio falha com erro
	// interno — nunca "desliga silenciosamente" em produção.
	ResendAPIKey    string
	ResendFromEmail string
	FrontURL        string

	// UploadDir e a pasta onde as fotos de produto enviadas pelo
	// lojista sao gravadas (UPLOAD_DIR); o conteudo e servido
	// publicamente em /uploads/{store_id}/{arquivo}. Em producao
	// (Render), disco local e efemero: trocar por storage de objetos
	// quando o volume nao puder ser persistido.
	UploadDir string

	// Google OAuth2 (login com conta Google).
	GoogleClientID     string
	GoogleClientSecret string
	GoogleRedirectURI  string

	// CookieSecure força o atributo Secure dos cookies (nil = inferir de FrontURL).
	CookieSecure *bool
}

// Defaults do rate limit: burst menor que a taxa, para negar rajada.
const (
	defaultIPPerMin    = 10
	defaultIPBurst     = 5
	defaultEmailPerMin = 5
	defaultEmailBurst  = 3
)

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("lendo .env: %w", err)
		}

		log.Println("Sem .env, usando variaveis de ambiente")
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL nao definida")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	secretKey := os.Getenv("SECRET_KEY")
	if len(secretKey) < 32 {
		return nil, errors.New("SECRET_KEY deve possuir pelo menos, 32 bytes")
	}

	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("PORT invalida: %q", port)
	}

	ipPerMin, err := inteiroPositivo("RATE_LIMIT_IP_PER_MIN", defaultIPPerMin)
	if err != nil {
		return nil, err
	}

	ipBurst, err := inteiroPositivo("RATE_LIMIT_IP_BURST", defaultIPBurst)
	if err != nil {
		return nil, err
	}

	emailPerMin, err := inteiroPositivo("RATE_LIMIT_EMAIL_PER_MIN", defaultEmailPerMin)
	if err != nil {
		return nil, err
	}

	emailBurst, err := inteiroPositivo("RATE_LIMIT_EMAIL_BURST", defaultEmailBurst)
	if err != nil {
		return nil, err
	}

	resendFrom := os.Getenv("RESEND_FROM_EMAIL")
	if resendFrom == "" {
		resendFrom = "onboarding@resend.dev"
	}

	frontURL := os.Getenv("FRONT_URL")
	if frontURL == "" {
		frontURL = "http://localhost:5173"
	}
	frontURL = strings.TrimRight(frontURL, "/")

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}

	trusted := listaDeEnv("TRUSTED_PROXIES")
	for _, cidr := range trusted {
		if _, _, err := net.ParseCIDR(cidr); err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES invalida: %q", cidr)
		}
	}

	return &Config{
		DatabaseURL:          dsn,
		Port:                 port,
		RateLimitIPPerMin:    ipPerMin,
		RateLimitIPBurst:     ipBurst,
		RateLimitEmailPerMin: emailPerMin,
		RateLimitEmailBurst:  emailBurst,
		CORSOrigins:          listaDeEnv("CORS_ORIGINS"),
		TrustedProxies:       trusted,
		SecretKey:            []byte(secretKey),
		ResendAPIKey:         os.Getenv("RESEND_KEY"),
		ResendFromEmail:      resendFrom,
		FrontURL:             frontURL,
		UploadDir:            uploadDir,
		GoogleClientID:       os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:   os.Getenv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectURI:    os.Getenv("GOOGLE_REDIRECT_URI"),
		CookieSecure:         lerBoolOpcional("COOKIE_SECURE"),
	}, nil
}

// lerBoolOpcional devolve nil quando a variavel nao foi definida.
func lerBoolOpcional(nome string) *bool {
	valor := strings.TrimSpace(os.Getenv(nome))
	if valor == "" {
		return nil
	}
	b, err := strconv.ParseBool(valor)
	if err != nil {
		return nil
	}
	return &b
}

// inteiroPositivo falha no boot com valor ausente/zero/negativo: limite
// "desligado silenciosamente" é pior que subir quebrado.
func inteiroPositivo(nome string, padrao int) (int, error) {
	valor := os.Getenv(nome)
	if valor == "" {
		return padrao, nil
	}

	n, err := strconv.Atoi(valor)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s invalida: %q", nome, valor)
	}

	return n, nil
}

// listaDeEnv separa por vírgula, remove espaços e ignora itens vazios.
func listaDeEnv(nome string) []string {
	var itens []string

	for _, item := range strings.Split(os.Getenv(nome), ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			itens = append(itens, item)
		}
	}

	return itens
}
