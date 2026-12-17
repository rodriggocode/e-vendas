package addresses

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/addresses"
	"strings"
)

type UpdateInput struct {
	CustomerID    string
	AddressID     string
	Label         *string
	RecipientName *string
	AddressLine   *string
	Number        *string
	Complement    *string
	Neighborhood  *string
	City          *string
	State         *string
	PostalCode    *string
	IsDefault     *bool
}

func (uc *AddressUseCase) UpdateAddress(ctx context.Context, in UpdateInput) (*addresses.Address, error) {
	in.CustomerID = strings.TrimSpace(in.CustomerID)
	in.AddressID = strings.TrimSpace(in.AddressID)

	if in.CustomerID == "" || in.AddressID == "" {
		return nil, &domain.ValidationError{Message: "endereco invalido"}
	}

	if in.Label != nil {
		v := strings.TrimSpace(*in.Label)
		in.Label = &v
	}

	if in.RecipientName != nil {
		v := strings.TrimSpace(*in.RecipientName)
		in.RecipientName = &v
	}

	if in.AddressLine != nil {
		v := strings.TrimSpace(*in.AddressLine)
		in.AddressLine = &v
		if v == "" {
			return nil, &domain.ValidationError{Message: "endereco e obrigatorio"}
		}
	}

	if in.Number != nil {
		v := strings.TrimSpace(*in.Number)
		in.Number = &v
		if v == "" {
			return nil, &domain.ValidationError{Message: "numero e obrigatorio"}
		}
	}

	if in.Complement != nil {
		v := strings.TrimSpace(*in.Complement)
		in.Complement = &v
	}

	if in.Neighborhood != nil {
		v := strings.TrimSpace(*in.Neighborhood)
		in.Neighborhood = &v
		if v == "" {
			return nil, &domain.ValidationError{Message: "bairro e obrigatorio"}
		}
	}

	if in.City != nil {
		v := strings.TrimSpace(*in.City)
		in.City = &v
		if v == "" {
			return nil, &domain.ValidationError{Message: "cidade e obrigatoria"}
		}
	}

	if in.State != nil {
		v := strings.TrimSpace(strings.ToUpper(*in.State))
		in.State = &v
		if len(v) != 2 {
			return nil, &domain.ValidationError{Message: "estado deve ter 2 letras (UF)"}
		}
	}

	if in.PostalCode != nil {
		v := strings.TrimSpace(*in.PostalCode)
		in.PostalCode = &v
	}

	addr := &addresses.Address{
		ID:         in.AddressID,
		CustomerID: in.CustomerID,
		IsDefault:  false,
	}

	_ = addr

	return uc.repo.UpdateAddress(ctx, &addresses.Address{
		ID:            in.AddressID,
		CustomerID:    in.CustomerID,
		Label:         strOrEmpty(in.Label),
		RecipientName: strOrEmpty(in.RecipientName),
		AddressLine:   strOrEmpty(in.AddressLine),
		Number:        strOrEmpty(in.Number),
		Complement:    strOrEmpty(in.Complement),
		Neighborhood:  strOrEmpty(in.Neighborhood),
		City:          strOrEmpty(in.City),
		State:         strOrEmpty(in.State),
		PostalCode:    strOrEmpty(in.PostalCode),
		IsDefault:     boolOrFalse(in.IsDefault),
	}, in.Label != nil, in.RecipientName != nil, in.AddressLine != nil, in.Number != nil,
		in.Complement != nil, in.Neighborhood != nil, in.City != nil, in.State != nil,
		in.PostalCode != nil, in.IsDefault != nil)
}

func strOrEmpty(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func boolOrFalse(p *bool) bool {
	if p == nil {
		return false
	}
	return *p
}
