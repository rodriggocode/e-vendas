package storeinvites

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_invites"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/security"
)

type AcceptInput struct {
	UserName         string
	UserEmail        string
	UserPhone        string
	Password         string
	StoreName        string
	StoreDescription string
	StoreWhatsApp    string
	StoreCity        string
}

// AcceptStoreInvite e o aceite publico do convite: confere o token
// (pelo hash), preenche o que faltar com os dados do convite e chama
// o repository, que cria usuario + loja pending + vinculo do dono na
// mesma transacao. As regras de status/expiracao sao reconferidas la
// dentro, com o convite travado (FOR UPDATE), contra corrida.
func (uc *StoreInviteUseCase) AcceptStoreInvite(ctx context.Context, rawToken string, in AcceptInput) (*storeinvites.StoreInvite, error) {
	token := strings.ToLower(strings.TrimSpace(rawToken))
	if !isHexOfLen(token, 64) {
		return nil, &domain.ValidationError{Message: "token invalido"}
	}
	sum := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(sum[:])

	invite, err := uc.repo.GetStoreInviteByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, err
	}
	if invite.Status != storeinvites.StatusPending {
		return nil, &domain.ValidationError{Message: "convite nao esta pendente"}
	}
	if !invite.ExpiresAt.After(time.Now()) {
		return nil, &domain.ValidationError{Message: "convite expirado"}
	}

	userName := firstNonEmpty(in.UserName, invite.Name)
	userEmail := strings.ToLower(firstNonEmpty(in.UserEmail, invite.Email))
	userPhone := digitsOnly(firstNonEmpty(in.UserPhone, invite.Phone))
	storeWhats := digitsOnly(firstNonEmpty(in.StoreWhatsApp, userPhone, invite.Phone))
	storeName := strings.TrimSpace(in.StoreName)
	storeCity := strings.TrimSpace(in.StoreCity)

	if err := validateAccept(userName, userEmail, userPhone, in.Password, storeName, in.StoreDescription, storeWhats, storeCity); err != nil {
		return nil, err
	}

	slug := stores.Slugify(storeName)
	if len(slug) > 60 {
		slug = strings.TrimRight(slug[:60], "-")
	}
	if slug == "" {
		return nil, &domain.ValidationError{Message: "nome da loja invalido para gerar endereco"}
	}

	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return nil, fmt.Errorf("hash da senha: %w", err)
	}

	return uc.repo.AcceptStoreInvite(ctx, tokenHash, &storeinvites.AcceptedInvite{
		UserName:         userName,
		UserEmail:        userEmail,
		UserPhone:        userPhone,
		PasswordHash:     string(hash),
		StoreName:        storeName,
		StoreDescription: strings.TrimSpace(in.StoreDescription),
		StoreWhatsApp:    storeWhats,
		StoreCity:        storeCity,
		StoreSlug:        slug,
	})
}

func validateAccept(userName, userEmail, userPhone, password, storeName, storeDescription, storeWhats, storeCity string) error {
	if n := utf8.RuneCountInString(userName); n < 2 || n > 120 {
		return &domain.ValidationError{Message: "nome deve ter entre 2 e 120 caracteres"}
	}
	if userEmail == "" {
		return &domain.ValidationError{Message: "email obrigatorio"}
	}
	if parsed, err := mail.ParseAddress(userEmail); err != nil || parsed.Address != userEmail {
		return &domain.ValidationError{Message: "email invalido"}
	}
	if userPhone != "" && (len(userPhone) < 10 || len(userPhone) > 13) {
		return &domain.ValidationError{Message: "telefone invalido"}
	}
	if len(password) < 8 || len(password) > 72 {
		return &domain.ValidationError{Message: "a senha deve ter entre 8 e 72 caracteres"}
	}
	if n := utf8.RuneCountInString(storeName); n < 2 || n > 120 {
		return &domain.ValidationError{Message: "nome da loja deve ter entre 2 e 120 caracteres"}
	}
	if utf8.RuneCountInString(storeDescription) > 500 {
		return &domain.ValidationError{Message: "descricao deve ter no maximo 500 caracteres"}
	}
	if len(storeWhats) < 10 || len(storeWhats) > 13 {
		return &domain.ValidationError{Message: "whatsapp da loja invalido"}
	}
	if n := utf8.RuneCountInString(storeCity); n < 2 || n > 100 {
		return &domain.ValidationError{Message: "cidade deve ter entre 2 e 100 caracteres"}
	}
	return nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func isHexOfLen(s string, n int) bool {
	if len(s) != n {
		return false
	}
	for _, r := range s {
		isDigit := r >= '0' && r <= '9'
		isHexLetter := r >= 'a' && r <= 'f'
		if !isDigit && !isHexLetter {
			return false
		}
	}
	return true
}
