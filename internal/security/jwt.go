package security

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	jwt "github.com/golang-jwt/jwt/v5"
)

// pgxpool DB pool para persistência de revocação de tokens.
// Definido como variável de pacote para ser definido no initialization
// do router (Router(db, cfg) chama security.SetDB(db)).
var DB *pgxpool.Pool

// SetDB define o pool de conexões PostgreSQL para uso na verificação
// e persistência de tokens revogados. Isso permite que a revogação
// sobreviva a reinícios de processo.
func SetDB(db *pgxpool.Pool) {
	DB = db
}

// Validade do token de login: sem "manter conectado" ele vence em
// 6h; com a opcao marcada, 3 dias (reduzido de 7). O front salva o
// token no localStorage/sem sessao conforme a mesma opcao, mas quem
// manda na expiracao real e o exp deste JWT (o front descarta token
// vencido) — por isso o lembrar precisa chegar ate aqui.
//
// O esquema de autenticacao do app e Bearer (header Authorization):
// e o que o front usa e o que extractToken le. O cookie de
// internal/config/cookie.go era codigo morto (nunca chamado) e foi
// removido na auditoria de seguranca.
const (
	TokenTTLNormal   = 6 * time.Hour
	TokenTTLRemember = 3 * 24 * time.Hour

	TokenIssuer   = "e-vendas"
	TokenAudience = "e-vendas-api"
)

// Revogacao em memoria do processo: blacklist por jti (logout) e
// corte por usuario (tokens emitidos antes do corte, ex.: apos reset
// de senha). Simples e suficiente para a instancia unica atual;
// reiniciar o processo limpa a blacklist (os tokens voltam a valer
// ate o exp) — blacklist persistente (banco/Redis) e evolucao futura.
var (
	revokedMu     sync.Mutex
	revokedTokens = map[string]time.Time{} // jti -> exp
	revokedBefore = map[int]int64{}        // userID -> unix do corte (iat < corte = revogado)
)

func pruneRevokedLocked(now time.Time) {
	for jti, exp := range revokedTokens {
		if !exp.After(now) {
			delete(revokedTokens, jti)
		}
	}
}

// RevokeCurrentToken revoga o token que veio na requisicao (logout):
// o jti entra na blacklist ate o exp do proprio token. A revogação
// também é persistida no banco de dados para sobreviver a reinícios.
func RevokeCurrentToken(r *http.Request, secretKey []byte) error {
	token, err := parseToken(r, secretKey)
	if err != nil {
		return err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return errors.New("token inválido")
	}
	jti, _ := claims["jti"].(string)
	expFloat, _ := claims["exp"].(float64)
	if jti == "" {
		return errors.New("token sem jti")
	}
	revokedMu.Lock()
	defer revokedMu.Unlock()
	pruneRevokedLocked(time.Now())
	revokedTokens[jti] = time.Unix(int64(expFloat), 0)
	// Persistir no banco de dados para sobrevivência a reinícios
	if DB != nil {
		expiresAt := time.Unix(int64(expFloat), 0)
		_, err := DB.Exec(context.Background(),
			"INSERT INTO token_revoked (jti, expires_at) VALUES ($1, $2) ON CONFLICT (jti) DO UPDATE SET expires_at = $2",
			jti, expiresAt,
		)
		if err != nil {
			// Log error but don't fail the logout; in-memory blacklist still works
			_ = err
		}
	}
	return nil
}

// RevokeUserTokensBefore revoga todos os tokens do usuario emitidos
// antes de cutoff (uso apos reset de senha: sessao antiga nao sobrevive
// a troca de senha).
func RevokeUserTokensBefore(userID int, cutoff time.Time) {
	if userID <= 0 {
		return
	}
	revokedMu.Lock()
	defer revokedMu.Unlock()
	revokedBefore[userID] = cutoff.Unix()
}

func tokenRevogado(claims jwt.MapClaims) bool {
	revokedMu.Lock()
	defer revokedMu.Unlock()
	pruneRevokedLocked(time.Now())
	// Extrair jti com type assertion (como feito no código original)
	jti, jtiOk := claims["jti"].(string)
	// Declarar id e iat uma única vez (usados tanto na verificação DB quanto no corte)
	idFloat, okID := claims["id"].(float64)
	iatFloat, okIat := claims["iat"].(float64)
	// Verificar blacklist em memória
	if jtiOk && jti != "" {
		if _, rev := revokedTokens[jti]; rev {
			return true
		}
	}
	// Verificar persistencia no banco de dados
	if DB != nil {
		if okID && okIat && jtiOk {
			var expiresAt time.Time
			err := DB.QueryRow(context.Background(),
				"SELECT expires_at FROM token_revoked WHERE jti = $1 AND expires_at > $2",
				jti, time.Now(),
			).Scan(&expiresAt)
			if err == nil && !expiresAt.IsZero() && int64(iatFloat) < int64(expiresAt.Unix()) {
				return true
			}
		}
	}
	// Verificar corte por usuario (tokens emitidos antes do corte)
	if okID && okIat {
		if corte, ok := revokedBefore[int(idFloat)]; ok && int64(iatFloat) < corte {
			return true
		}
	}
	return false
}

// GenerationToken gera o token padrao (6h), usado por quem nao tem
// o contexto do login (testes, fluxos internos).
func GenerationToken(id int, secretKey []byte) (string, error) {
	return generationToken(id, secretKey, TokenTTLNormal)
}

// GenerationTokenLembrar gera o token do login: validade longa
// (3 dias) quando o usuario marcou "manter conectado".
func GenerationTokenLembrar(id int, secretKey []byte, lembrar bool) (string, error) {
	ttl := TokenTTLNormal
	if lembrar {
		ttl = TokenTTLRemember
	}
	return generationToken(id, secretKey, ttl)
}

func generationToken(id int, secretKey []byte, ttl time.Duration) (string, error) {
	if id <= 0 {
		return "", errors.New("ID inválido")
	}

	if len(secretKey) < 32 {
		return "", errors.New("SECRET_KEY deve possuir pelo menos 32 bytes")
	}

	now := time.Now()

	jtiRaw := make([]byte, 16)
	if _, err := rand.Read(jtiRaw); err != nil {
		return "", fmt.Errorf("gerar jti do token: %w", err)
	}

	claims := jwt.MapClaims{
		"authorized": true,
		"id":         id,
		"iss":        TokenIssuer,
		"aud":        TokenAudience,
		"jti":        hex.EncodeToString(jtiRaw),
		"iat":        now.Unix(),
		"exp":        now.Add(ttl).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(secretKey)
}

func parseToken(r *http.Request, secretKey []byte) (*jwt.Token, error) {
	if len(secretKey) < 32 {
		return nil, errors.New("SECRET_KEY inválida")
	}

	tokenString := extractToken(r)
	if tokenString == "" {
		return nil, errors.New("token ausente")
	}

	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (interface{}, error) {
			return returnKey(token, secretKey)
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuedAt(),
		jwt.WithIssuer(TokenIssuer),
		jwt.WithAudience(TokenAudience),
	)
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && tokenRevogado(claims) {
		return nil, errors.New("token revogado")
	}
	return token, nil
}

func ValidateToken(r *http.Request, secretKey []byte) error {
	token, err := parseToken(r, secretKey)
	if err != nil {
		return err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return errors.New("token inválido")
	}

	if _, ok := claims["exp"].(float64); !ok {
		return errors.New("claim exp inválida")
	}

	if _, ok := claims["iat"].(float64); !ok {
		return errors.New("claim iat inválida")
	}

	if authorized, ok := claims["authorized"].(bool); !ok || !authorized {
		return errors.New("token não autorizado")
	}

	id, ok := claims["id"].(float64)
	if !ok || id <= 0 || id != float64(int(id)) {
		return errors.New("ID inválido")
	}

	return nil
}

func ExtractUserID(r *http.Request, secretKey []byte) (int, error) {
	token, err := parseToken(r, secretKey)
	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return 0, errors.New("token inválido")
	}

	if authorized, ok := claims["authorized"].(bool); !ok || !authorized {
		return 0, errors.New("token não autorizado")
	}

	id, ok := claims["id"].(float64)
	if !ok || id <= 0 || id != float64(int(id)) {
		return 0, errors.New("ID inválido")
	}

	return int(id), nil
}

func extractToken(r *http.Request) string {
	parts := strings.Fields(r.Header.Get("Authorization"))

	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}

	// Fallback: token enviado pelo cookie HttpOnly definido no login.
	if cookie, err := r.Cookie("access_token"); err == nil && cookie.Value != "" {
		return cookie.Value
	}

	return ""
}

func returnKey(token *jwt.Token, secretKey []byte) (interface{}, error) {
	if token.Method != jwt.SigningMethodHS256 {
		return nil, fmt.Errorf(
			"método de assinatura inesperado: %v",
			token.Header["alg"],
		)
	}

	return secretKey, nil
}
