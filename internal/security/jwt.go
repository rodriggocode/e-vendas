package security

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

func GenerationToken(id int, secretKey []byte) (string, error) {
	if id <= 0 {
		return "", errors.New("ID inválido")
	}

	if len(secretKey) < 32 {
		return "", errors.New("SECRET_KEY deve possuir pelo menos 32 bytes")
	}

	now := time.Now()

	claims := jwt.MapClaims{
		"authorized": true,
		"id":         id,
		"iat":        now.Unix(),
		"exp":        now.Add(6 * time.Hour).Unix(),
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

	return jwt.Parse(
		tokenString,
		func(token *jwt.Token) (interface{}, error) {
			return returnKey(token, secretKey)
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuedAt(),
	)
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
