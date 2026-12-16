package stores

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
)

// ListStoresForAdmin e a fila do admin: sem status lista todas;
// "?status=pending" e a fila de aprovacao (loja nova nasce pending e
// so aparece no catalogo publico depois de aprovada).
func (uc *StoreUseCase) ListStoresForAdmin(ctx context.Context, status string) ([]stores.AdminStore, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	switch stores.StoreStatus(status) {
	case "", stores.StoreStatusPending, stores.StoreStatusActive,
		stores.StoreStatusSuspended, stores.StoreStatusRejected:
	default:
		return nil, &domain.ValidationError{Message: "status invalido: use pending, active, suspended ou rejected"}
	}
	return uc.repo.ListStoresForAdmin(ctx, status)
}

// UpdateStoreStatus aprova/suspende/rejeita a loja (so admin, conferido
// no handler com RequireAdmin). Transicoes validas pela rota:
// pending -> active (aprova), pending -> rejected (exige motivo),
// active -> suspended (tira do catalogo) e qualquer -> active.
// "pending" nao volta por esta rota: loja nova ja nasce pending.
func (uc *StoreUseCase) UpdateStoreStatus(ctx context.Context, adminID int, storeID string, status, rejectionReason string) (*stores.Store, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	reason := strings.TrimSpace(rejectionReason)

	switch stores.StoreStatus(status) {
	case "active", "suspended":
		reason = ""
	case "rejected":
		if reason == "" {
			return nil, &domain.ValidationError{Message: "informe o motivo da rejeicao"}
		}
		if utf8.RuneCountInString(reason) > 500 {
			return nil, &domain.ValidationError{Message: "motivo da rejeicao deve ter no maximo 500 caracteres"}
		}
	default:
		return nil, &domain.ValidationError{Message: "status invalido: use active, suspended ou rejected"}
	}

	store, err := uc.repo.UpdateStoreStatus(ctx, storeID, stores.StoreStatus(status), reason)
	if err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "auditoria: status da loja alterado pelo admin",
		"op", "stores.update_status", "user_id", adminID, "store_id", storeID, "status", status)
	return store, nil
}

// DeleteStoreForAdmin exclui a loja a pedido do admin (ex.: lojista
// que nao pagou). O dono NAO apaga a propria loja — a rota antiga do
// lojista foi removida (decisao do Rodrigo, 2026-12-15); so o admin
// exclui. Loja com pedidos volta ErrConflict no repositorio.
// Apos apagar, remove as fotos da loja do disco (best effort: se
// falhar, os arquivos orfaos nao sao listados nem servidos).
func (uc *StoreUseCase) DeleteStoreForAdmin(ctx context.Context, adminID int, storeID string) error {
	if err := uc.repo.AdminDeleteStore(ctx, storeID); err != nil {
		return err
	}

	if uc.uploadDir != "" {
		if err := os.RemoveAll(filepath.Join(uc.uploadDir, storeID)); err != nil {
			slog.WarnContext(ctx, "nao foi possivel remover fotos da loja excluida",
				"op", "stores.admin_delete.cleanup", "user_id", adminID, "store_id", storeID)
		}
	}

	slog.InfoContext(ctx, "auditoria: loja excluida pelo admin",
		"op", "stores.admin_delete", "user_id", adminID, "store_id", storeID)
	return nil
}
