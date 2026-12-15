package storeinvites

import storeinvites "e-vendas/internal/domain/store_invites"

type StoreInviteUseCase struct {
	repo storeinvites.Repository
}

func NewStoreInviteUseCase(repo storeinvites.Repository) *StoreInviteUseCase {
	return &StoreInviteUseCase{repo: repo}
}
