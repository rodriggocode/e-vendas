package security

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func tokenValidadeSegundos(t *testing.T, token string) float64 {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("token sem 3 partes: %q", token)
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("payload nao decodifica: %v", err)
	}
	var claims struct {
		Exp float64 `json:"exp"`
		Iat float64 `json:"iat"`
	}
	if err := json.Unmarshal(raw, &claims); err != nil {
		t.Fatalf("payload nao e JSON: %v", err)
	}
	return claims.Exp - claims.Iat
}

// O "manter conectado" precisa encurtar/esticar o exp de verdade:
// so salvar no localStorage nao adianta se o token vence em 6h igual.
func TestGenerationTokenLembrarValidades(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")

	curto, err := GenerationTokenLembrar(1, secret, false)
	if err != nil {
		t.Fatalf("gerar token curto: %v", err)
	}
	if got := tokenValidadeSegundos(t, curto); got != (6 * time.Hour).Seconds() {
		t.Fatalf("sem lembrar: validade %v, esperado %v", got, (6 * time.Hour).Seconds())
	}

	longo, err := GenerationTokenLembrar(1, secret, true)
	if err != nil {
		t.Fatalf("gerar token longo: %v", err)
	}
	if got := tokenValidadeSegundos(t, longo); got != (3 * 24 * time.Hour).Seconds() {
		t.Fatalf("com lembrar: validade %v, esperado %v", got, (3 * 24 * time.Hour).Seconds())
	}

	// GenerationToken (testes/fluxos internos) continua o padrao de 6h.
	padrao, err := GenerationToken(1, secret)
	if err != nil {
		t.Fatalf("gerar token padrao: %v", err)
	}
	if got := tokenValidadeSegundos(t, padrao); got != (6 * time.Hour).Seconds() {
		t.Fatalf("padrao: validade %v, esperado %v", got, (6 * time.Hour).Seconds())
	}
}
