package storeinvites

import (
	"context"
)

type Repository interface {
	CreateStoreInvite(ctx context.Context, invite *StoreInvite) error
	ListStoreInvites(ctx context.Context, adminID int) ([]StoreInvite, error)
	RevokeStoreInvite(ctx context.Context, adminID int, inviteID string) error
	GetStoreInviteByTokenHash(ctx context.Context, tokenHash string) (*StoreInvite, error)
	AcceptStoreInvite(ctx context.Context, tokenHash string, accepted *AcceptedInvite) (*StoreInvite, error)
}

// AcceptedInvite carrega os dados ja validados (e a senha ja com hash)
// do aceite: o repository grava usuario + loja pending + vinculo do
// dono na mesma transacao e marca o convite como accepted.
type AcceptedInvite struct {
	UserName         string
	UserEmail        string
	UserPhone        string
	PasswordHash     string
	StoreName        string
	StoreDescription string
	StoreWhatsApp    string
	StoreCity        string
	StoreSlug        string
}
