package stores

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"strings"
	"unicode"
	"unicode/utf8"
)

type StoreUseCase struct {
	repo stores.Repository
	// uploadDir guarda as fotos de produto da loja; a exclusao pelo
	// admin remove a pasta da loja depois de apagar o registro.
	uploadDir string
}

func NewStoreUseCase(repo stores.Repository, uploadDir string) *StoreUseCase {
	return &StoreUseCase{repo: repo, uploadDir: uploadDir}
}

type CreateInput struct {
	Name        string
	Description string
	WhatsApp    string
	City        string
}

func (uc *StoreUseCase) CreateStore(ctx context.Context, ownerID int, in CreateInput) (*stores.Store, error) {

	store := &stores.Store{
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		WhatsApp:    onlyDigits(in.WhatsApp),
		City:        strings.TrimSpace(in.City),
		State:       "MA",

		AcceptsPickup:          true,
		AcceptsDelivery:        false,
		AcceptedPaymentMethods: []string{"pix", "cash", "credit_card", "debit_card"},
	}

	if err := validateCreate(store); err != nil {
		return nil, err
	}

	slug := stores.Slugify(store.Name)
	if len(slug) > 60 {
		slug = strings.TrimRight(slug[:60], "-")
	}

	if slug == "" {
		return nil, &domain.ValidationError{Message: "o nome precisa ter letras ou numeros"}
	}

	store.Slug = slug

	if err := uc.repo.CreateStore(ctx, ownerID, store); err != nil {
		return nil, err
	}

	return store, nil
}

func validateCreate(s *stores.Store) error {
	if n := utf8.RuneCountInString(s.Name); n < 2 || n > 120 {
		return &domain.ValidationError{Message: "nome deve ter entre 2 e 120 caracteres"}
	}

	if utf8.RuneCountInString(s.Description) > 500 {
		return &domain.ValidationError{Message: "descrição deve ter no máximo 500 caracteres"}
	}

	if n := len(s.WhatsApp); n < 10 || n > 13 {
		return &domain.ValidationError{Message: "whatsApp invalido"}
	}

	if n := utf8.RuneCountInString(s.City); n < 2 || n > 100 {
		return &domain.ValidationError{Message: "cidade deve ter entre 2 e 100 caracteres"}
	}

	return nil
}

func onlyDigits(s string) string {

	var b strings.Builder

	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}

	}

	return b.String()
}
