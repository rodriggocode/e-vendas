package stores

import (
	"context"
	"log/slog"

	"e-vendas/internal/domain/stores"
)

// SetStorePaused liga/desliga a pausa da loja (switch "loja
// aberta/fechada" do painel do lojista). Pausada, a loja continua no
// catalogo com o aviso "loja fechada", mas a criacao de pedido e
// recusada (orders.create). O papel owner e conferido no handler.
func (uc *StoreUseCase) SetStorePaused(ctx context.Context, userID int, storeID string, paused bool) (*stores.Store, error) {
	store, err := uc.repo.UpdateStorePaused(ctx, storeID, paused)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "auditoria: pausa da loja alterada",
		"op", "stores.pause", "user_id", userID, "store_id", storeID, "paused", paused)
	return store, nil
}
