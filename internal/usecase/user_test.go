package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"e-vendas/internal/domain"
	"e-vendas/internal/security"
)

type fakeUserRepository struct {
	created         domain.User
	id              int
	err             error
	called          bool
	receivedCtx     context.Context
	current         domain.User
	passwordHash    string
	passwordHashErr error
	updateCalled    bool
	deleteCalled    bool
}

func (f *fakeUserRepository) CreateUser(ctx context.Context, user domain.User) (int, error) {
	f.called = true
	f.receivedCtx = ctx
	f.created = user
	return f.id, f.err
}

func (f *fakeUserRepository) GetUsers(ctx context.Context) ([]domain.User, error) {
	return nil, nil
}

func (f *fakeUserRepository) UpdateUser(ctx context.Context, id int, name, email, phone string) (domain.User, error) {
	f.updateCalled = true
	return domain.User{ID: id, Name: name, Email: email, Phone: phone, Active: true}, nil
}

func (f *fakeUserRepository) DeleteUser(ctx context.Context, id int) error {
	f.deleteCalled = true
	return nil
}

func (f *fakeUserRepository) UserByID(ctx context.Context, id int) (domain.User, error) {
	if f.current.ID != 0 {
		return f.current, nil
	}
	return domain.User{ID: id, Name: "QA", Email: "qa@example.com", Active: true}, nil
}

func (f *fakeUserRepository) PasswordHashByID(ctx context.Context, id int) (string, error) {
	return f.passwordHash, f.passwordHashErr
}

func TestCreateUser_HashesSenhaAntesDeSalvar(t *testing.T) {
	repo := &fakeUserRepository{id: 42}
	uc := NewUserUsecase(repo)

	criado, err := uc.CreateUser(context.Background(), "João", "joao@example.com", "11999998888", "senha-plana")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	if !repo.called {
		t.Fatal("repositório não foi chamado")
	}
	if criado.ID != 42 {
		t.Errorf("ID = %d, esperado 42", criado.ID)
	}
	if repo.created.Name != "João" || repo.created.Email != "joao@example.com" || repo.created.Phone != "11999998888" {
		t.Errorf("usuário enviado = %+v", repo.created)
	}
	if repo.created.PasswordHash == "senha-plana" {
		t.Fatal("senha foi gravada em texto plano")
	}
	if err := security.CheckPassword(repo.created.PasswordHash, "senha-plana"); err != nil {
		t.Errorf("hash gravada não corresponde à senha informada: %v", err)
	}
}

func TestCreateUser_PropagaErroDoRepositorio(t *testing.T) {
	repo := &fakeUserRepository{err: domain.ErrConflict}
	uc := NewUserUsecase(repo)

	_, err := uc.CreateUser(context.Background(), "João", "joao@example.com", "", "senha12345")
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("erro = %v, esperado domain.ErrConflict", err)
	}
}

func TestCreateUser_PassaContextoParaRepositorio(t *testing.T) {
	type ctxKey struct{}
	ctx := context.WithValue(context.Background(), ctxKey{}, "valor")

	repo := &fakeUserRepository{id: 1}
	uc := NewUserUsecase(repo)

	if _, err := uc.CreateUser(ctx, "João", "joao@example.com", "", "senha12345"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if repo.receivedCtx.Value(ctxKey{}) != "valor" {
		t.Error("contexto não foi repassado ao repositório")
	}
}

// Regressão: a validação de cadastro deve ser aplicada antes de gravar.
func TestCreateUser_RejeitaEntradaInvalida(t *testing.T) {
	casos := []struct {
		nome            string
		nomeIn, emailIn string
		phoneIn         string
		senhaIn         string
	}{
		{"nome vazio", "", "joao@example.com", "", "senha12345"},
		{"nome longo", strings.Repeat("a", 121), "joao@example.com", "", "senha12345"},
		{"email vazio", "João", "", "", "senha12345"},
		{"email inválido", "João", "não-e-mail", "", "senha12345"},
		{"senha curta", "João", "joao@example.com", "", "1234567"},
		{"senha longa", "João", "joao@example.com", "", strings.Repeat("a", 73)},
		{"telefone curto", "João", "joao@example.com", "123", "senha12345"},
		{"telefone não numérico", "João", "joao@example.com", "abc-def", "senha12345"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			repo := &fakeUserRepository{id: 1}
			uc := NewUserUsecase(repo)

			_, err := uc.CreateUser(context.Background(), c.nomeIn, c.emailIn, c.phoneIn, c.senhaIn)
			if err == nil {
				t.Fatalf("CreateUser aceitou entrada inválida: nome=%q email=%q fone=%q senha=%q", c.nomeIn, c.emailIn, c.phoneIn, c.senhaIn)
			}
			var validation *domain.ValidationError
			if !errors.As(err, &validation) {
				t.Errorf("erro = %v, esperado *domain.ValidationError", err)
			}
			if repo.called {
				t.Error("repositório não deveria ser chamado com dados inválidos")
			}
		})
	}
}

func TestCreateUser_NormalizaTelefone(t *testing.T) {
	repo := &fakeUserRepository{id: 1}
	uc := NewUserUsecase(repo)

	if _, err := uc.CreateUser(context.Background(), "João", "joao@example.com", "(11) 99999-8888", "senha12345"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if repo.created.Phone != "11999998888" {
		t.Errorf("Phone = %q, esperado 11999998888", repo.created.Phone)
	}
}

func TestCreateUser_AplicaTrimEmNomeEEmail(t *testing.T) {
	repo := &fakeUserRepository{id: 1}
	uc := NewUserUsecase(repo)

	if _, err := uc.CreateUser(context.Background(), "  João  ", "  joao@example.com  ", "", "senha12345"); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}
	if repo.created.Name != "João" || repo.created.Email != "joao@example.com" {
		t.Errorf("usuário enviado = %+v", repo.created)
	}
}

func TestValidateRegister_RejeitaEntradaInvalida(t *testing.T) {
	casos := []struct {
		nome            string
		nomeIn, emailIn string
		phoneIn         string
		senhaIn         string
	}{
		{"nome vazio", "", "joao@example.com", "", "senha12345"},
		{"nome longo", strings.Repeat("a", 121), "joao@example.com", "", "senha12345"},
		{"email vazio", "João", "", "", "senha12345"},
		{"email inválido", "João", "não-e-mail", "", "senha12345"},
		{"senha curta", "João", "joao@example.com", "", "1234567"},
		{"senha longa", "João", "joao@example.com", "", strings.Repeat("a", 73)},
		{"telefone curto", "João", "joao@example.com", "123", "senha12345"},
	}

	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var validation *domain.ValidationError
			if err := validateRegister(c.nomeIn, c.emailIn, c.phoneIn, c.senhaIn); !errors.As(err, &validation) {
				t.Errorf("validateRegister(%q, %q, %q, %q) = %v, esperado *domain.ValidationError", c.nomeIn, c.emailIn, c.phoneIn, c.senhaIn, err)
			}
		})
	}
}

func TestValidateRegister_AceitaEntradaValida(t *testing.T) {
	if err := validateRegister("João", "joao@example.com", "11999998888", "senha12345"); err != nil {
		t.Errorf("validateRegister com telefone rejeitou entrada válida: %v", err)
	}
	if err := validateRegister("João", "joao@example.com", "", "senha12345"); err != nil {
		t.Errorf("validateRegister sem telefone rejeitou entrada válida: %v", err)
	}
}

func TestOnlyDigits(t *testing.T) {
	casos := map[string]string{
		"(11) 99999-8888":  "11999998888",
		"55 85 99999-9999": "5585999999999",
		"":                 "",
		"abc":              "",
	}

	for entrada, esperado := range casos {
		if got := onlyDigits(entrada); got != esperado {
			t.Errorf("onlyDigits(%q) = %q, esperado %q", entrada, got, esperado)
		}
	}
}

func hashDeSenha(t *testing.T, senha string) string {
	t.Helper()
	hash, err := security.HashPassword(senha)
	if err != nil {
		t.Fatalf("gerando hash de teste: %v", err)
	}
	return string(hash)
}

// Regressão (b9ed195): trocar o e-mail exige a senha atual correta.
func TestUpdateUser_TrocaDeEmailExigeSenhaAtual(t *testing.T) {
	repo := &fakeUserRepository{
		current:      domain.User{ID: 7, Name: "QA", Email: "antigo@example.com", Active: true},
		passwordHash: hashDeSenha(t, "senha12345"),
	}
	uc := NewUserUsecase(repo)

	_, err := uc.UpdateUser(context.Background(), 7, "QA", "novo@example.com", "", "senha-errada")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("senha errada: err = %v, esperado ErrInvalidCredentials", err)
	}
	if repo.updateCalled {
		t.Error("UpdateUser chamou o repositório mesmo com senha atual incorreta")
	}

	if _, err := uc.UpdateUser(context.Background(), 7, "QA", "novo@example.com", "", "senha12345"); err != nil {
		t.Fatalf("senha correta: %v", err)
	}
	if !repo.updateCalled {
		t.Error("UpdateUser não chamou o repositório com a senha correta")
	}
}

// Manter o mesmo e-mail (mesmo que em caixa diferente) não deve exigir senha.
func TestUpdateUser_MesmoEmailNaoExigeSenhaAtual(t *testing.T) {
	repo := &fakeUserRepository{
		current: domain.User{ID: 7, Name: "QA", Email: "qa@example.com", Active: true},
		// passwordHash vazio: se o usecase consultar, CheckPassword falha e o teste quebra.
	}
	uc := NewUserUsecase(repo)

	if _, err := uc.UpdateUser(context.Background(), 7, "QA Novo", "QA@example.com", "11999998888", ""); err != nil {
		t.Fatalf("mesmo e-mail sem senha atual: %v", err)
	}
	if !repo.updateCalled {
		t.Error("UpdateUser não chamou o repositório")
	}
}

func TestDeleteUser_SenhaIncorretaNaoDeleta(t *testing.T) {
	repo := &fakeUserRepository{passwordHash: hashDeSenha(t, "senha12345")}
	uc := NewUserUsecase(repo)

	err := uc.DeleteUser(context.Background(), 7, "senha-errada")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("err = %v, esperado ErrInvalidCredentials", err)
	}
	if repo.deleteCalled {
		t.Error("DeleteUser chamou o repositório com senha incorreta")
	}
}

func TestDeleteUser_SenhaCorretaDeleta(t *testing.T) {
	repo := &fakeUserRepository{passwordHash: hashDeSenha(t, "senha12345")}
	uc := NewUserUsecase(repo)

	if err := uc.DeleteUser(context.Background(), 7, "senha12345"); err != nil {
		t.Fatalf("senha correta: %v", err)
	}
	if !repo.deleteCalled {
		t.Error("DeleteUser não chamou o repositório")
	}
}

func TestDeleteUser_IDInvalidoNaoConsultaHash(t *testing.T) {
	repo := &fakeUserRepository{}
	uc := NewUserUsecase(repo)

	for _, id := range []int{0, -1} {
		if err := uc.DeleteUser(context.Background(), id, "senha12345"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("DeleteUser(%d): err = %v, esperado ErrNotFound", id, err)
		}
	}
	if repo.deleteCalled {
		t.Error("DeleteUser chamou o repositório com id inválido")
	}
}
