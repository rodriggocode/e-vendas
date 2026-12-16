package admin

import (
	"context"

	"e-vendas/internal/domain/admin"
)

type AdminUseCase struct {
	repo admin.Repository
}

func NewAdminUseCase(repo admin.Repository) *AdminUseCase {
	return &AdminUseCase{repo: repo}
}

// GetOverview devolve os contadores da Visao geral do admin.
func (uc *AdminUseCase) GetOverview(ctx context.Context) (*admin.Overview, error) {
	return uc.repo.GetOverview(ctx)
}
