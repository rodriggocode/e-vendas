package stores

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"strings"
	"unicode/utf8"
)

type UpdateInput struct {
	Name                   string
	Description            string
	WhatsApp               string
	AddressLine            string
	Neighborhood           string
	City                   string
	LogoURL                string
	AcceptsPickup          bool
	AcceptsDelivery        bool
	AcceptedPaymentMethods []string
	PixKey                 string
	PixKeyType             string
}

func (uc *StoreUseCase) UpdateStore(ctx context.Context, storeID string, in UpdateInput) (*stores.Store, error) {

	store := &stores.Store{
		ID:                     storeID,
		Name:                   strings.TrimSpace(in.Name),
		Description:            strings.TrimSpace(in.Description),
		WhatsApp:               onlyDigits(in.WhatsApp),
		AddressLine:            strings.TrimSpace(in.AddressLine),
		Neighborhood:           strings.TrimSpace(in.Neighborhood),
		City:                   strings.TrimSpace(in.City),
		LogoURL:                strings.TrimSpace(in.LogoURL),
		State:                  "MA",
		AcceptsPickup:          in.AcceptsPickup,
		AcceptsDelivery:        in.AcceptsDelivery,
		AcceptedPaymentMethods: in.AcceptedPaymentMethods,
	}

	pixType, pixKey, err := normalizePixKey(in.PixKeyType, in.PixKey)
	if err != nil {
		return nil, err
	}
	store.PixKeyType = pixType
	store.PixKey = pixKey

	if err := validateCreate(store); err != nil {
		return nil, err
	}

	if err := validateUpdate(store); err != nil {
		return nil, err
	}

	if err := uc.repo.UpdateStore(ctx, storeID, store); err != nil {
		return nil, err
	}

	return store, nil

}

func validateUpdate(s *stores.Store) error {

	if utf8.RuneCountInString(s.AddressLine) > 500 {
		return &domain.ValidationError{Message: "endereço deve ter no máximo 500 caracteres"}
	}

	if utf8.RuneCountInString(s.Neighborhood) > 100 {
		return &domain.ValidationError{Message: "bairro deve ter no máximo 100 caracteres"}
	}

	if !s.AcceptsPickup && !s.AcceptsDelivery {
		return &domain.ValidationError{Message: "a loja precisa aceitar retirada ou entrega"}
	}

	if len(s.AcceptedPaymentMethods) == 0 {
		return &domain.ValidationError{Message: "informe pelo menos uma forma de pagamento"}
	}

	for _, method := range s.AcceptedPaymentMethods {
		switch method {
		case "pix", "cash", "credit_card", "debit_card", "card_on_delivery":
		default:
			return &domain.ValidationError{Message: "formato de pagamento invalido"}
		}
	}

	return nil

}
