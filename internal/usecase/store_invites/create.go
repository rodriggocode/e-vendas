package storeinvites

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_invites"
)

type CreateInput struct {
	Name          string
	Email         string
	Phone         string
	ExpiresInDays int
}

// CreatedInvite e a resposta unica da criacao: o convite (sem o hash)
// mais o token puro, que so existe aqui e so aparece esta vez. O link
// que o admin manda ao lojista e /convite-loja/<token> no frontend.
type CreatedInvite struct {
	*storeinvites.StoreInvite
	Token string `json:"token"`
}

func (uc *StoreInviteUseCase) CreateStoreInvite(ctx context.Context, adminID int, in CreateInput) (*CreatedInvite, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, fmt.Errorf("gerar token do convite: %w", err)
	}
	token := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))

	days := in.ExpiresInDays
	if days == 0 {
		days = 7
	}

	invite := &storeinvites.StoreInvite{
		TokenHash: hex.EncodeToString(sum[:]),
		Email:     strings.ToLower(strings.TrimSpace(in.Email)),
		Name:      strings.TrimSpace(in.Name),
		Phone:     digitsOnly(in.Phone),
		ExpiresAt: time.Now().AddDate(0, 0, days),
		CreatedBy: adminID,
	}

	if err := validateCreate(invite, days); err != nil {
		return nil, err
	}

	if err := uc.repo.CreateStoreInvite(ctx, invite); err != nil {
		return nil, err
	}

	return &CreatedInvite{StoreInvite: invite, Token: token}, nil
}

func validateCreate(inv *storeinvites.StoreInvite, days int) error {
	if inv.CreatedBy <= 0 {
		return &domain.ValidationError{Message: "admin invalido"}
	}
	if days < 1 || days > 30 {
		return &domain.ValidationError{Message: "expires_in_days deve ser entre 1 e 30"}
	}
	if utf8.RuneCountInString(inv.Name) > 255 {
		return &domain.ValidationError{Message: "nome excede o tamanho permitido"}
	}
	if inv.Email != "" {
		parsed, err := mail.ParseAddress(inv.Email)
		if err != nil || parsed.Address != inv.Email {
			return &domain.ValidationError{Message: "email invalido"}
		}
	}
	if inv.Phone != "" && (utf8.RuneCountInString(inv.Phone) < 10 || utf8.RuneCountInString(inv.Phone) > 13) {
		return &domain.ValidationError{Message: "telefone invalido"}
	}
	return nil
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
