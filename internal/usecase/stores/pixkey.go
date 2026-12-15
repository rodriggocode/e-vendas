package stores

import (
	"net/mail"
	"strings"
	"unicode"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
)

// normalizePixKey valida e normaliza o par tipo+chave Pix da loja
// (migration 000027). Os dois andam juntos: sem os dois volta
// ("","") e o UPDATE grava NULL nos dois; um sozinho e 422.
func normalizePixKey(tipo, chave string) (string, string, error) {
	tipo = strings.ToLower(strings.TrimSpace(tipo))
	chave = strings.TrimSpace(chave)

	if tipo == "" && chave == "" {
		return "", "", nil
	}
	if tipo == "" || chave == "" {
		return "", "", &domain.ValidationError{Message: "informe o tipo e a chave Pix da loja"}
	}

	switch tipo {
	case stores.PixKeyTypeCPF:
		digits := stripDocPunct(chave)
		if !onlyDigitsLen(digits, 11) {
			return "", "", &domain.ValidationError{Message: "chave Pix CPF invalida: informe 11 digitos"}
		}
		return tipo, digits, nil
	case stores.PixKeyTypeCNPJ:
		digits := stripDocPunct(chave)
		if !onlyDigitsLen(digits, 14) {
			return "", "", &domain.ValidationError{Message: "chave Pix CNPJ invalida: informe 14 digitos"}
		}
		return tipo, digits, nil
	case stores.PixKeyTypeEmail:
		lower := strings.ToLower(chave)
		parsed, err := mail.ParseAddress(lower)
		if err != nil || parsed.Address != lower {
			return "", "", &domain.ValidationError{Message: "chave Pix de e-mail invalida"}
		}
		return tipo, parsed.Address, nil
	case stores.PixKeyTypePhone:
		normalized, ok := normalizePixPhone(chave)
		if !ok {
			return "", "", &domain.ValidationError{Message: "chave Pix de telefone invalida: informe o celular com DDD"}
		}
		return tipo, normalized, nil
	case stores.PixKeyTypeRandom:
		lower := strings.ToLower(chave)
		if !uuidPixFormat(lower) {
			return "", "", &domain.ValidationError{Message: "chave aleatoria invalida: copie o codigo gerado pelo seu banco"}
		}
		return tipo, lower, nil
	default:
		return "", "", &domain.ValidationError{Message: "tipo de chave Pix invalido: use cpf, cnpj, email, phone ou random"}
	}
}

// stripDocPunct tira so a pontuacao usual de documento (., /, - e
// espaco); qualquer outro caractere fica e reprova no len/digitos.
func stripDocPunct(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '.' || r == '/' || r == '-' || r == ' ':
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func onlyDigitsLen(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// normalizePixPhone grava a chave de telefone no formato internacional
// +55DDDnumero, que e o formato que o Pix usa para chave de telefone.
// Aceita digitacao nacional (DDD+numero, com ou sem +55/pontuacao);
// letra em qualquer posicao reprova.
func normalizePixPhone(s string) (string, bool) {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return "", false
		}
	}
	digits := onlyDigits(s)
	hasPlus := strings.HasPrefix(strings.TrimSpace(s), "+")

	switch {
	case hasPlus:
		if !(len(digits) == 12 || len(digits) == 13) || !strings.HasPrefix(digits, "55") {
			return "", false
		}
	case len(digits) == 10 || len(digits) == 11:
		digits = "55" + digits
	case (len(digits) == 12 || len(digits) == 13) && strings.HasPrefix(digits, "55"):
	default:
		return "", false
	}

	// DDD nao comeca com 0.
	if len(digits) < 4 || digits[2] == '0' {
		return "", false
	}
	return "+" + digits, true
}

// uuidPixFormat: chave aleatoria e um UUID (EVP gerado pelo banco).
func uuidPixFormat(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		switch i {
		case 8, 13, 18, 23:
			if r != '-' {
				return false
			}
		default:
			isHex := (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f')
			if !isHex {
				return false
			}
		}
	}
	return true
}
