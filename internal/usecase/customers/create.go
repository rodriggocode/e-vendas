package customers

import (
	"context"
	"net/mail"
	"strings"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/customers"
)

type CustomerUseCase struct {
	repo customers.Repository
}

func NewCustomerUseCase(repo customers.Repository) *CustomerUseCase {
	return &CustomerUseCase{repo: repo}
}

type CreateInput struct {
	Name    string
	Phone   string
	Email   string
	CpfCnpj string
}

func (uc *CustomerUseCase) CreateCustomer(ctx context.Context, storeID string, in CreateInput) (*customers.Customer, error) {
	customer := &customers.Customer{
		StoreID: storeID,
		Name:    strings.TrimSpace(in.Name),
		Phone:   strings.TrimSpace(in.Phone),
		Email:   strings.ToLower(strings.TrimSpace(in.Email)),
		CpfCnpj: normalizeCpfCnpj(in.CpfCnpj),
		Active:  true,
	}

	if err := validateCustomer(customer); err != nil {
		return nil, err
	}

	if err := uc.repo.CreateCustomer(ctx, storeID, customer); err != nil {
		return nil, err
	}

	return customer, nil
}

func validateCustomer(c *customers.Customer) error {
	if n := utf8.RuneCountInString(c.Name); n < 2 || n > 255 {
		return &domain.ValidationError{Message: "nome deve ter entre 2 e 255 caracteres"}
	}

	if c.Email != "" {
		if _, err := mail.ParseAddress(c.Email); err != nil {
			return &domain.ValidationError{Message: "email invalido"}
		}
	}

	if len(c.Email) > 255 || len(c.Phone) > 255 {
		return &domain.ValidationError{Message: "algum campo excede o tamanho permitido"}
	}

	if c.CpfCnpj != "" && !cpfCnpjValido(c.CpfCnpj) {
		return &domain.ValidationError{Message: "cpf_cnpj invalido: informe 11 digitos (CPF) ou 14 digitos (CNPJ)"}
	}

	return nil
}

// normalizeCpfCnpj tira so a pontuacao usual de digitacao (., /, - e
// espaco). Outro caractere fica no texto de proposito: a validacao
// reprova, em vez de o documento virar outro numero em silencio.
func normalizeCpfCnpj(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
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

// cpfCnpjValido: CPF (11) ou CNPJ (14), so digitos. Digito verificador
// nao e conferido aqui (mesmo nivel da validacao de telefone/e-mail).
func cpfCnpjValido(s string) bool {
	if len(s) != 11 && len(s) != 14 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
