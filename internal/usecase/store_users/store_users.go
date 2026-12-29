package store_users

import (
	"context"
	"strings"
	"time"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_users"
)

type UseCase struct {
	repo store_users.Repository
}

func NewUseCase(repo store_users.Repository) *UseCase {
	return &UseCase{repo: repo}
}

// CreateInput recebe os dados do vendedor/funcionario a ser cadastrado na loja.
type CreateInput struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
	Role  string `json:"role"` // "staff" ou "seller"
}

// Create cadastra um vendedor/funcionario na loja. So o dono (owner) pode fazer.
func (uc *UseCase) Create(ctx context.Context, storeID string, actorID int, in CreateInput) (*store_users.StoreUser, error) {
	// So owner pode cadastrar vendedor.
	role, _, err := uc.repo.Membership(ctx, actorID, storeID)
	if err != nil {
		return nil, err
	}
	if role != "owner" {
		return nil, &domain.ValidationError{Message: "apenas o dono da loja pode cadastrar vendedor"}
	}

	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	phone := strings.TrimSpace(in.Phone)
	if name == "" || email == "" {
		return nil, &domain.ValidationError{Message: "nome e email sao obrigatorios"}
	}

	roleToUse := in.Role
	if roleToUse == "" {
		roleToUse = "staff"
	}
	if roleToUse != "staff" && roleToUse != "seller" {
		return nil, &domain.ValidationError{Message: "papel invalido: use 'staff' ou 'seller'"}
	}

	su := &store_users.StoreUser{
		StoreID: storeID,
		Role:    roleToUse,
		Name:    name,
		Email:   email,
		Phone:   phone,
	}
	if err := uc.repo.Create(ctx, su); err != nil {
		return nil, err
	}
	return su, nil
}

// List devolve os vendedores/funcionarios de uma loja.
func (uc *UseCase) List(ctx context.Context, storeID string, actorID int) ([]store_users.StoreUser, error) {
	if _, err := uc.checkMember(ctx, storeID, actorID); err != nil {
		return nil, err
	}
	return uc.repo.List(ctx, storeID)
}

// Get devolve um vendedor especifico da loja.
func (uc *UseCase) Get(ctx context.Context, storeID string, userID int, actorID int) (*store_users.StoreUser, error) {
	if _, err := uc.checkMember(ctx, storeID, actorID); err != nil {
		return nil, err
	}
	return uc.repo.Get(ctx, storeID, userID)
}

// UpdateInput recebe os campos que podem ser alterados de um vendedor.
type UpdateInput struct {
	Name   *string `json:"name"`
	Phone  *string `json:"phone"`
	Role   *string `json:"role"`
	Active *bool   `json:"active"`
}

// Update atualiza um vendedor da loja. So o dono pode alterar.
func (uc *UseCase) Update(ctx context.Context, storeID string, userID int, actorID int, in UpdateInput) (*store_users.StoreUser, error) {
	if _, err := uc.checkOwner(ctx, storeID, actorID); err != nil {
		return nil, err
	}

	if in.Role != nil && *in.Role != "owner" && *in.Role != "staff" && *in.Role != "seller" {
		return nil, &domain.ValidationError{Message: "papel invalido: use 'owner', 'staff' ou 'seller'"}
	}

	updates := store_users.StoreUserUpdates{
		Name:   in.Name,
		Phone:  in.Phone,
		Role:   in.Role,
		Active: in.Active,
	}
	if err := uc.repo.Update(ctx, storeID, userID, updates); err != nil {
		return nil, err
	}
	return uc.repo.Get(ctx, storeID, userID)
}

// Delete remove um vendedor da loja. So o dono pode excluir; nao pode
// excluir a si mesmo nem o unico owner da loja.
func (uc *UseCase) Delete(ctx context.Context, storeID string, userID int, actorID int) error {
	if _, err := uc.checkOwner(ctx, storeID, actorID); err != nil {
		return err
	}
	if actorID == userID {
		return &domain.ValidationError{Message: "o dono nao pode excluir a si mesmo"}
	}
	return uc.repo.Delete(ctx, storeID, userID)
}

// SalesReport devolve o resumo de vendas por vendedor da loja no periodo.
// Somente o dono pode consultar.
func (uc *UseCase) SalesReport(ctx context.Context, storeID string, actorID int, from, to time.Time) ([]store_users.SalesReportItem, error) {
	if _, err := uc.checkOwner(ctx, storeID, actorID); err != nil {
		return nil, err
	}
	return uc.repo.SalesReport(ctx, storeID, from, to)
}

func (uc *UseCase) checkMember(ctx context.Context, storeID string, actorID int) (string, error) {
	role, _, err := uc.repo.Membership(ctx, actorID, storeID)
	if err != nil {
		return "", err
	}
	if role == "" {
		return "", &domain.ValidationError{Message: "acesso negado a esta loja"}
	}
	return role, nil
}

func (uc *UseCase) checkOwner(ctx context.Context, storeID string, actorID int) (string, error) {
	role, err := uc.checkMember(ctx, storeID, actorID)
	if err != nil {
		return "", err
	}
	if role != "owner" {
		return "", &domain.ValidationError{Message: "apenas o dono da loja pode fazer isso"}
	}
	return role, nil
}

var _ = time.Second
