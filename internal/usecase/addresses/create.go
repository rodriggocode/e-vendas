package addresses

import (
	"context"
	"strings"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/addresses"
)

type CreateInput struct {
	CustomerID    string
	Label         string
	RecipientName string
	AddressLine   string
	Number        string
	Complement    string
	Neighborhood  string
	City          string
	State         string
	PostalCode    string
	IsDefault     bool
}

func (uc *AddressUseCase) CreateAddress(ctx context.Context, in CreateInput) (*addresses.Address, error) {
	in.CustomerID = strings.TrimSpace(in.CustomerID)
	in.Label = strings.TrimSpace(in.Label)
	in.RecipientName = strings.TrimSpace(in.RecipientName)
	in.AddressLine = strings.TrimSpace(in.AddressLine)
	in.Number = strings.TrimSpace(in.Number)
	in.Complement = strings.TrimSpace(in.Complement)
	in.Neighborhood = strings.TrimSpace(in.Neighborhood)
	in.City = strings.TrimSpace(in.City)
	in.State = strings.TrimSpace(strings.ToUpper(in.State))
	in.PostalCode = strings.TrimSpace(in.PostalCode)

	if in.CustomerID == "" {
		return nil, &domain.ValidationError{Message: "customer_id e obrigatorio"}
	}
	if in.AddressLine == "" {
		return nil, &domain.ValidationError{Message: "endereco e obrigatorio"}
	}
	if in.Number == "" {
		return nil, &domain.ValidationError{Message: "numero e obrigatorio"}
	}
	if in.Neighborhood == "" {
		return nil, &domain.ValidationError{Message: "bairro e obrigatorio"}
	}
	if in.City == "" {
		return nil, &domain.ValidationError{Message: "cidade e obrigatoria"}
	}
	if len(in.State) != 2 {
		return nil, &domain.ValidationError{Message: "estado deve ter 2 letras (UF)"}
	}

	addr := &addresses.Address{
		CustomerID:    in.CustomerID,
		Label:         in.Label,
		RecipientName: in.RecipientName,
		AddressLine:   in.AddressLine,
		Number:        in.Number,
		Complement:    in.Complement,
		Neighborhood:  in.Neighborhood,
		City:          in.City,
		State:         in.State,
		PostalCode:    in.PostalCode,
		IsDefault:     in.IsDefault,
	}

	if err := uc.repo.CreateAddress(ctx, addr); err != nil {
		return nil, err
	}
	return addr, nil
}
