package storeinvites

import (
	"context"
	"strings"

	"e-vendas/internal/domain"
)

// RevokeStoreInvite cancela o convite pendente (o token para de valer
// na hora, mesmo antes de expirar). So quem criou o convite (created_by)
// ou e membro da loja aceita vinculada pode revogar; o repositorio
// devolve ErrForbidden nos demais casos.
func (uc *StoreInviteUseCase) RevokeStoreInvite(ctx context.Context, adminID int, inviteID string) error {
	if adminID <= 0 {
		return &domain.ValidationError{Message: "admin invalido"}
	}
	if strings.TrimSpace(inviteID) == "" {
		return &domain.ValidationError{Message: "id invalido"}
	}
	return uc.repo.RevokeStoreInvite(ctx, adminID, inviteID)
}
