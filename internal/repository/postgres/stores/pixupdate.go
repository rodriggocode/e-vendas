package stores

import (
	"context"
	"errors"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
)

// UpdateStorePix grava somente os dados de pagamento da loja (chave Pix
// e, quando enviada, instrucoes). O endereco e validado no handler
// (RequireStoreMember + papel owner); aqui a transacao e um UPDATE so.
func (repo *StoreRepository) UpdateStorePix(ctx context.Context, storeID, pixKey, pixKeyType string, paymentInstructions *string) (*stores.Store, error) {
	store, err := scanStore(repo.db.QueryRow(ctx, `
		UPDATE stores SET
			pix_key = NULLIF($2, ''),
			pix_key_type = NULLIF($3, ''),
			payment_instructions = CASE WHEN $4::text IS NULL THEN payment_instructions ELSE NULLIF($4::text, '') END
		WHERE id = $1::uuid
		RETURNING `+storeColumns, storeID, pixKey, pixKeyType, paymentInstructions))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, postgres.ErroDB(ctx, "stores.pix_update", err)
	}
	return store, nil
}
