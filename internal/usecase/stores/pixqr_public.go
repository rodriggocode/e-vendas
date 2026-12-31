package stores

import (
	"context"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
)

// StorePixQRPublic gera o BR Code Pix da loja para o checkout do cliente.
// Nao exige autenticacao de dono; apenas le a loja publica por ID.
func (uc *StoreUseCase) StorePixQRPublic(ctx context.Context, storeID string, amountCents *int64) (*PixQRResult, error) {
	if amountCents != nil && *amountCents <= 0 {
		return nil, &domain.ValidationError{Message: "amount_cents invalido"}
	}

	store, err := uc.repo.GetStoreByIDPublic(ctx, storeID)
	if err != nil {
		return nil, err
	}
	if store.PixKey == "" {
		return nil, &domain.ValidationError{Message: "loja sem chave Pix cadastrada"}
	}

	code, err := stores.BuildPixBRCode(store.PixKey, store.Name, store.City, amountCents)
	if err != nil {
		return nil, &domain.ValidationError{Message: "nao foi possivel gerar o QR code Pix da loja"}
	}

	return &PixQRResult{
		BRCode:      code,
		PixKeyType:  store.PixKeyType,
		AmountCents: amountCents,
	}, nil
}
