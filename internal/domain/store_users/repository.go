package store_users

import (
	"context"
	"time"
)

type Repository interface {
	// Membership devolve o papel do usuario na loja (ou "" se nao for membro).
	Membership(ctx context.Context, userID int, storeID string) (role string, storeExists bool, err error)

	// Create vincula um usuario a uma loja como staff. Erro se ja existir vinculo.
	Create(ctx context.Context, su *StoreUser) error

	// List devolve todos os membros (staff + owner) de uma loja com dados do usuario.
	List(ctx context.Context, storeID string) ([]StoreUser, error)

	// Get devolve um membro especifico da loja.
	Get(ctx context.Context, storeID string, userID int) (*StoreUser, error)

	// Update atualiza dados do usuario (nome, telefone) e/ou papel na loja.
	Update(ctx context.Context, storeID string, userID int, updates StoreUserUpdates) error

	// Delete remove o vinculo usuario-loja. Erro se for o unico owner da loja.
	Delete(ctx context.Context, storeID string, userID int) error

	// SalesReport agrega vendas (orders pagas) por vendedor da loja em um periodo.
	SalesReport(ctx context.Context, storeID string, from, to time.Time) ([]SalesReportItem, error)
}

// StoreUserUpdates especifica quais campos podem ser alterados de um vendedor.
type StoreUserUpdates struct {
	Name   *string
	Phone  *string
	Role   *string
	Active *bool
}
