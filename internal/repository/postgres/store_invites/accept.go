package storeinvites

import (
	"context"
	"errors"
	"fmt"
	"time"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_invites"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/repository/postgres"
	"github.com/jackc/pgx/v5"
)

const maxSlugTentativas = 50

// AcceptStoreInvite aceita o convite numa transacao so: trava o
// convite (FOR UPDATE), reconfere status/validade, cria o usuario,
// cria a loja pending (slug com sufixo em colisao, igual ao
// CreateStore), grava o dono em store_users e marca o aceite.
// Qualquer erro no meio desfaz tudo — nao fica usuario sem loja
// nem loja sem dono por convite aceito pela metade.
func (repo *StoreInviteRepository) AcceptStoreInvite(ctx context.Context, tokenHash string, accepted *storeinvites.AcceptedInvite) (*storeinvites.StoreInvite, error) {
	tx, err := repo.db.Begin(ctx)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "store_invites.accept.begin", err)
	}
	defer tx.Rollback(ctx)

	var inviteID string
	var status string
	var expiresAt time.Time
	err = tx.QueryRow(ctx, `
		SELECT id, status, expires_at
		FROM store_invites
		WHERE token_hash = $1
		FOR UPDATE`, tokenHash).Scan(&inviteID, &status, &expiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, mapInviteErr(ctx, "store_invites.accept.get", err)
	}
	if status != storeinvites.StatusPending {
		return nil, &domain.ValidationError{Message: "convite nao esta pendente"}
	}
	if !expiresAt.After(time.Now()) {
		return nil, &domain.ValidationError{Message: "convite expirado"}
	}

	var userID int
	err = tx.QueryRow(ctx, `
		INSERT INTO users (name, email, phone, password_hash)
		VALUES ($1, $2, NULLIF($3, ''), $4)
		RETURNING id`, accepted.UserName, accepted.UserEmail,
		accepted.UserPhone, accepted.PasswordHash).Scan(&userID)
	if err != nil {
		return nil, mapInviteErr(ctx, "store_invites.accept.user", err)
	}

	var storeID string
	criada := false
	for i := 1; i <= maxSlugTentativas; i++ {
		slug := accepted.StoreSlug
		if i > 1 {
			slug = fmt.Sprintf("%s-%d", accepted.StoreSlug, i)
		}
		err = tx.QueryRow(ctx, `
			INSERT INTO stores (name, slug, description, whatsapp, city, state, status,
			                    accepts_pickup, accepts_delivery, accepted_payment_methods)
			VALUES ($1, $2, NULLIF($3, ''), $4, $5, 'MA', $6, true, false, ARRAY['pix', 'cash']::text[])
			ON CONFLICT (slug) DO NOTHING
			RETURNING id`, accepted.StoreName, slug, accepted.StoreDescription,
			accepted.StoreWhatsApp, accepted.StoreCity,
			string(stores.StoreStatusPending)).Scan(&storeID)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // slug ocupado, tenta o proximo sufixo
		}
		if err != nil {
			return nil, mapInviteErr(ctx, "store_invites.accept.store", err)
		}
		criada = true
		break
	}
	if !criada {
		return nil, domain.ErrConflict
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO store_users (store_id, user_id, role) VALUES ($1::uuid, $2, $3)
	`, storeID, userID, stores.StoreRoleOwner); err != nil {
		return nil, mapInviteErr(ctx, "store_invites.accept.owner", err)
	}

	invite, err := scanStoreInvite(tx.QueryRow(ctx, `
		UPDATE store_invites
		SET status = 'accepted', accepted_store_id = $2::uuid, accepted_user_id = $3
		WHERE id = $1::uuid AND status = 'pending'
		RETURNING `+inviteColumns, inviteID, storeID, userID))
	if err != nil {
		return nil, mapInviteErr(ctx, "store_invites.accept.update", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, postgres.ErroDB(ctx, "store_invites.accept.commit", err)
	}
	return invite, nil
}
