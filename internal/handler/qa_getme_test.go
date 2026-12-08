package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"e-vendas/internal/domain"
	"e-vendas/internal/middleware"
	"e-vendas/internal/usecase"
)

// Testes QA (Bruna, 2026-12-07) da rota nova GET /api/v1/users/me (GetMe),
// sobre o codigo local ainda nao commitado do Rodrigo. Reaproveita
// qaSecret, countingWriter, qaToken e qaDo de qa_delete_test.go (mesmo pacote).

func qaMuxGetMe(repo *fakeUserRepository) http.Handler {
	h := NewUserHandler(usecase.NewUserUsecase(repo))
	auth := middleware.Authentication(qaSecret, repo)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/users/me", auth(h.GetMe))
	return mux
}

func TestQA_GetMe_Sucesso200DTO(t *testing.T) {
	repo := &fakeUserRepository{userByID: domain.User{
		ID: 7, Name: "Maria QA", Email: "maria@example.com", Phone: "11999998888",
		PasswordHash: "hash-que-nao-pode-vazar", Active: true, IsPlatformAdmin: true,
	}}
	h := qaMuxGetMe(repo)

	cw, rec := qaDo(t, h, http.MethodGet, "/api/v1/users/me", qaToken(t, 7), "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200; corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.byID != 7 {
		t.Errorf("repo.UserByID recebeu id=%d, esperado 7 (id do token)", repo.byID)
	}
	if cw.headerCalls != 1 {
		t.Errorf("WriteHeader chamado %d vezes, esperado 1", cw.headerCalls)
	}
	if strings.Contains(rec.Body.String(), "hash-que-nao-pode-vazar") || strings.Contains(rec.Body.String(), "password") {
		t.Errorf("resposta vazou senha/hash: %s", rec.Body.String())
	}

	var dto UserResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &dto); err != nil {
		t.Fatalf("corpo nao e JSON valido: %v (%s)", err, rec.Body.String())
	}
	if dto.ID != 7 || dto.Name != "Maria QA" || dto.Email != "maria@example.com" || dto.Phone != "11999998888" || !dto.Active || !dto.IsPlatformAdmin {
		t.Errorf("DTO = %+v, nao bate com o usuario do fake", dto)
	}
}

func TestQA_GetMe_SemToken401(t *testing.T) {
	repo := &fakeUserRepository{}
	h := qaMuxGetMe(repo)

	_, rec := qaDo(t, h, http.MethodGet, "/api/v1/users/me", "", "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401; corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.byID != 0 {
		t.Errorf("repo nao deveria ser chamado sem token, byID=%d", repo.byID)
	}
}

func TestQA_GetMe_NaoEncontrado404(t *testing.T) {
	repo := &fakeUserRepository{userByIDErr: domain.ErrNotFound}
	h := qaMuxGetMe(repo)

	_, rec := qaDo(t, h, http.MethodGet, "/api/v1/users/me", qaToken(t, 7), "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, esperado 404 com code not_found; corpo: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"not_found"`) {
		t.Errorf("corpo sem code not_found: %s", rec.Body.String())
	}
}

func TestQA_GetMe_Inativo404(t *testing.T) {
	// Usuario deletado (active=false) com token ainda valido: a rota
	// deve responder 404, nao devolver o perfil.
	repo := &fakeUserRepository{userByID: domain.User{ID: 7, Name: "Maria QA", Email: "maria@example.com", Active: false}}
	h := qaMuxGetMe(repo)

	_, rec := qaDo(t, h, http.MethodGet, "/api/v1/users/me", qaToken(t, 7), "")

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, esperado 404 para usuario inativo; corpo: %s", rec.Code, rec.Body.String())
	}
}

func TestQA_GetMe_ErroInterno500EnvelopeUmaVez(t *testing.T) {
	repo := &fakeUserRepository{userByIDErr: errors.New("db down segredo-xyz")}
	h := qaMuxGetMe(repo)

	cw, rec := qaDo(t, h, http.MethodGet, "/api/v1/users/me", qaToken(t, 7), "")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, esperado 500; corpo: %s", rec.Code, rec.Body.String())
	}
	if cw.headerCalls != 1 {
		t.Errorf("WriteHeader chamado %d vezes, esperado 1", cw.headerCalls)
	}
	if strings.Contains(rec.Body.String(), "segredo-xyz") {
		t.Errorf("corpo vazou detalhe interno: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"internal_error"`) {
		t.Errorf("esperado envelope internal_error; corpo: %s", rec.Body.String())
	}
}

func TestQA_UserByID_UsecaseIDInvalido404(t *testing.T) {
	uc := usecase.NewUserUsecase(&fakeUserRepository{})

	for _, id := range []int{0, -1} {
		_, err := uc.UserByID(context.Background(), id)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("UserByID(%d): err = %v, esperado ErrNotFound", id, err)
		}
	}
}

// Contrato atual do Authentication (b9ed195): usuário inativo (soft-delete) é
// barrado no middleware com 401, antes de chegar ao handler. Cobre o fluxo
// real de "token válido de usuário deletado".
func TestQA_GetMe_TokenDeUsuarioInativoRecebe401NoMiddleware(t *testing.T) {
	repo := &fakeUserRepository{inactive: true}
	h := qaMuxGetMe(repo)

	_, rec := qaDo(t, h, http.MethodGet, "/api/v1/users/me", qaToken(t, 7), "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401 (inativo barrado pelo middleware); corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.byID != 0 {
		t.Errorf("handler foi chamado para usuário inativo, byID=%d", repo.byID)
	}
}

// Falha do repositório ao checar 'active' também fecha com 401 (fail-closed).
func TestQA_GetMe_ErroNoActiveChecker401(t *testing.T) {
	repo := &fakeUserRepository{activeErr: errors.New("db down")}
	h := qaMuxGetMe(repo)

	_, rec := qaDo(t, h, http.MethodGet, "/api/v1/users/me", qaToken(t, 7), "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401 (fail-closed); corpo: %s", rec.Code, rec.Body.String())
	}
}
