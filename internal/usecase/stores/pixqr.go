package stores

import (
	"context"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
)

// PixQRResult e o BR Code estatico da chave da loja pronto para o
// front desenhar o QR Code e mostrar o copia e cola ao cliente.
type PixQRResult struct {
	BRCode      string `json:"br_code"`
	PixKeyType  string `json:"pix_key_type"`
	AmountCents *int64 `json:"amount_cents,omitempty"`
}

// StorePixQR gera o QR Code Pix (estatico/reutilizavel) da loja a
// partir da chave cadastrada no update da loja. amountCents opcional:
// com valor, o QR fixa aquele valor; sem, o cliente digita no banco.
// Este QR, sozinho, nao confirma pagamento no sistema (confirmacao
// automatica continua dependendo da cobranca dinamica do PSP).
func (uc *StoreUseCase) StorePixQR(ctx context.Context, userID int, storeID string, amountCents *int64) (*PixQRResult, error) {
	if amountCents != nil && *amountCents <= 0 {
		return nil, &domain.ValidationError{Message: "amount_cents invalido"}
	}

	store, err := uc.repo.GetStoreByID(ctx, userID, storeID)
	if err != nil {
		return nil, err
	}
	if store.PixKey == "" {
		return nil, &domain.ValidationError{Message: "cadastre a chave Pix da loja antes de gerar o QR code"}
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
