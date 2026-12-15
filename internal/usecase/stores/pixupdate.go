package stores

import (
	"context"
	"log/slog"
	"strings"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
)

// PixUpdateInput e o payload do endpoint dedicado de pagamento:
// separado do update generico da loja para a chave Pix nao andar
// junto de nome/descricao/endereco num payload so.
type PixUpdateInput struct {
	PixKey              string
	PixKeyType          string
	PaymentInstructions *string
}

// UpdateStorePix valida tipo+chave (normalizePixKey) e instrucoes e
// grava so os dados de pagamento. A linha de auditoria registra quem
// mexeu e em qual loja, nunca o valor da chave.
func (uc *StoreUseCase) UpdateStorePix(ctx context.Context, userID int, storeID string, in PixUpdateInput) (*stores.Store, error) {
	pixType, pixKey, err := normalizePixKey(in.PixKeyType, in.PixKey)
	if err != nil {
		return nil, err
	}
	if in.PaymentInstructions != nil {
		instr := strings.TrimSpace(*in.PaymentInstructions)
		if utf8.RuneCountInString(instr) > 1000 {
			return nil, &domain.ValidationError{Message: "instrucoes de pagamento devem ter no maximo 1000 caracteres"}
		}
		in.PaymentInstructions = &instr
	}

	store, err := uc.repo.UpdateStorePix(ctx, storeID, pixKey, pixType, in.PaymentInstructions)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "auditoria: dados de pagamento da loja atualizados",
		"op", "stores.pix_update", "user_id", userID, "store_id", storeID)
	return store, nil
}
