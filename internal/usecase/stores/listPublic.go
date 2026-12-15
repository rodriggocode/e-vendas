package stores

import (
	"context"
	"strings"

	"e-vendas/internal/domain/stores"
)

// ListPublicStores e a vitrine publica de lojas (sem auth), com filtro
// opcional por categoria (slug ou nome, como a tela manda).
func (uc *StoreUseCase) ListPublicStores(ctx context.Context, category string) ([]stores.PublicStore, error) {
	return uc.repo.ListPublicStores(ctx, strings.TrimSpace(category))
}
