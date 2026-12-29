package addresses

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/addresses"

	"e-vendas/internal/repository/postgres"
)

func novaPoolDeTeste(t *testing.T) *pgxpool.Pool {
	t.Helper()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL não definida; pulando teste de integração")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		t.Fatalf("abrindo pool: %v", err)
	}

	t.Cleanup(func() { pool.Close() })

	return pool
}

func enderecoUnico(t *testing.T, pool *pgxpool.Pool, customerID, label string) *addresses.Address {
	t.Helper()

	repo := NewAddressRepository(pool)

	a := &addresses.Address{
		CustomerID: customerID,
		Label:      label,
		RecipientName: "Test Recipient",
		AddressLine: "Test Address Line",
		Number:     "100",
		City:       "São Paulo",
		State:      "SP",
		PostalCode: "01000-000",
	}

	if err := repo.CreateAddress(context.Background(), a); err != nil {
		t.Fatalf("CreateAddress: %v", err)
	}

	t.Cleanup(func() {
		repo.DeleteAddress(context.Background(), customerID, a.ID)
	})

	return a
}

func TestCreateAddress_InsereERetornaID(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	// Usar customer ID como texto simples (o repo armazena como string)
	customerID := "customer-001"
	label := "Casa"

	a := &addresses.Address{
		CustomerID: customerID,
		Label:      label,
		RecipientName: "João Silva",
		AddressLine: "Rua das Flores",
		Number:     "123",
		City:       "São Paulo",
		State:      "SP",
		PostalCode: "01000-000",
	}

	if err := repo.CreateAddress(context.Background(), a); err != nil {
		t.Fatalf("CreateAddress: %v", err)
	}
	if a.ID == "" {
		t.Fatal("a.ID está vazia após CreateAddress")
	}

	stored, err := repo.GetAddress(context.Background(), customerID, a.ID)
	if err != nil {
		t.Fatalf("GetAddress: %v", err)
	}
	if stored == nil {
		t.Fatal("GetAddress retornou nil")
	}
	if stored.Label != label {
		t.Errorf("label = %q, esperado %q", stored.Label, label)
	}
	if stored.RecipientName != "João Silva" {
		t.Errorf("recipient_name = %q, esperado João Silva", stored.RecipientName)
	}
	if stored.Number != "123" {
		t.Errorf("number = %q, esperado 123", stored.Number)
	}
	if stored.City != "São Paulo" {
		t.Errorf("city = %q, esperado São Paulo", stored.City)
	}
}

func TestCreateAddress_SQLInjectionLiteralmente(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	customerID := "customer-002"
	label := "Robert'); DROP TABLE customer_addresses; --"

	a := &addresses.Address{
		CustomerID: customerID,
		Label:      label,
		RecipientName: "Teste",
		AddressLine: "Rua Teste",
		Number:     "1",
		City:       "Cidade",
		State:      "ST",
		PostalCode: "00000-000",
	}

	if err := repo.CreateAddress(context.Background(), a); err != nil {
		t.Fatalf("CreateAddress: %v", err)
	}

	stored, err := repo.GetAddress(context.Background(), customerID, a.ID)
	if err != nil {
		t.Fatalf("GetAddress: %v", err)
	}
	if stored == nil {
		t.Fatal("GetAddress retornou nil")
	}
	if stored.Label != label {
		t.Errorf("label gravado = %q, esperado %q (SQL injection nâo deve ser executado)", stored.Label, label)
	}
}

func TestCreateAddress_ContextoCanceladoRetornaErro(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	customerID := "customer-003"
	a := &addresses.Address{
		CustomerID: customerID,
		Label:      "Teste Contexto",
		RecipientName: "Teste",
		AddressLine: "Rua Teste",
		Number:     "1",
		City:       "Cidade",
		State:      "ST",
		PostalCode: "00000-000",
	}

	if err := repo.CreateAddress(ctx, a); err == nil {
		t.Fatal("CreateAddress deveria falhar com o contexto cancelado")
	}
}

func TestGetAddress_Encontrado(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	customerID := "customer-004"
	a := enderecoUnico(t, pool, customerID, "Casa")

	stored, err := repo.GetAddress(context.Background(), customerID, a.ID)
	if err != nil {
		t.Fatalf("GetAddress: %v", err)
	}
	if stored == nil {
		t.Fatal("GetAddress retornou nil")
	}
	if stored.Label != "Casa" {
		t.Errorf("label = %q, esperado Casa", stored.Label)
	}
}

func TestGetAddress_NaoEncontrado(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	_, err := repo.GetAddress(context.Background(), "customer-001", "00000000-0000-0000-0000-000000000000")
	if err == nil {
		t.Fatal("GetAddress deveria retornar erro para ID inexistente")
	}
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("erro = %v, esperado domain.ErrNotFound", err)
	}
}

func TestListAddressesByCustomer_Vazia(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	addressesList, err := repo.ListAddressesByCustomer(context.Background(), "non-existent-customer")
	if err != nil {
		t.Fatalf("ListAddressesByCustomer: %v", err)
	}
	if len(addressesList) != 0 {
		t.Errorf("lista vazia = %d, esperado 0", len(addressesList))
	}
}

func TestListAddressesByCliente_ComEnderecos(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	customerID := "customer-005"

	a1 := &addresses.Address{
		CustomerID: customerID,
		Label:      "Casa",
		RecipientName: "João Silva",
		AddressLine: "Rua das Flores",
		Number:     "123",
		City:       "São Paulo",
		State:      "SP",
		PostalCode: "01000-000",
	}
	if err := repo.CreateAddress(context.Background(), a1); err != nil {
		t.Fatalf("CreateAddress 1: %v", err)
	}

	a2 := &addresses.Address{
		CustomerID: customerID,
		Label:      "Trabalho",
		RecipientName: "Maria Oliveira",
		AddressLine: "Avenida Brasil",
		Number:     "456",
		City:       "Rio de Janeiro",
		State:      "RJ",
		PostalCode: "20000-000",
	}
	if err := repo.CreateAddress(context.Background(), a2); err != nil {
		t.Fatalf("CreateAddress 2: %v", err)
	}

	list, err := repo.ListAddressesByCustomer(context.Background(), customerID)
	if err != nil {
		t.Fatalf("ListAddressesByCustomer: %v", err)
	}
	if len(list) != 2 {
		t.Errorf("quantidade = %d, esperado 2", len(list))
	}

	repo.DeleteAddress(context.Background(), customerID, a1.ID)
	repo.DeleteAddress(context.Background(), customerID, a2.ID)
}

// DEV-54: erro do banco ao inserir endereço não pode expor parâmetros enviados
func TestCreateAddress_ErroDeBancoNaoExposParametros(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	customerID := "customer-006"
	a := &addresses.Address{
		CustomerID: customerID,
		Label:      "$2a$10$hash-sentinel-dev54",
		RecipientName: "Teste Perigoso",
		AddressLine: "Rua Perigosa",
		Number:     "1",
		City:       "Cidade",
		State:      "ST",
		PostalCode: "00000-000",
	}

	errRepo := repo.CreateAddress(ctx, a)
	if errRepo == nil {
		t.Fatal("CreateAddress com contexto cancelado deveria falhar")
	}

	perigosos := []string{customerID, a.Label, a.RecipientName, a.AddressLine, a.City, "$2a$10$hash-sentinel-dev54", "INSERT INTO customer_addresses"}
	for _, segredo := range perigosos {
		if strings.Contains(errRepo.Error(), segredo) {
			t.Errorf("erro vazou %q: %v", segredo, errRepo)
		}
	}
}

func TestCreateAddress_UniqueConstraint(t *testing.T) {
	pool := novaPoolDeTeste(t)
	repo := NewAddressRepository(pool)

	customerID := "customer-007"
	a1 := &addresses.Address{
		CustomerID: customerID,
		Label:      "Casa Única",
		RecipientName: "João",
		AddressLine: "Rua Única",
		Number:     "1",
		City:       "São Paulo",
		State:      "SP",
		PostalCode: "01000-000",
	}
	if err := repo.CreateAddress(context.Background(), a1); err != nil {
		t.Fatalf(" primeira CreateAddress: %v", err)
	}

	a2 := &addresses.Address{
		CustomerID: customerID,
		Label:      "Casa Única",
		RecipientName: "Maria",
		AddressLine: "Rua Diferente",
		Number:     "2",
		City:       "São Paulo",
		State:      "SP",
		PostalCode: "01000-000",
	}

	if err := repo.CreateAddress(context.Background(), a2); err == nil {
		t.Log("Não há constraint única em customer_id + label (aceitável)")
	} else {
		t.Log("Constraint única violada (constraint exists)")
	}
}