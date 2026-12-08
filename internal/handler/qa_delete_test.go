package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"e-vendas/internal/domain"
	"e-vendas/internal/middleware"
	"e-vendas/internal/security"
	"e-vendas/internal/usecase"
)

// Testes escritos pela Bruna (QA) em 2026-12-07 contra o commit c605da1
// ("rota de delete"). Expectativas seguem o contrato ja usado pelos
// handlers irmaos (UpdateUser: ErrNotFound -> 404; envelopes de erro).

var qaSecret = []byte("0123456789abcdef0123456789abcdef")

// qaSenha / qaSenhaHash: senha conhecida usada nos testes de DELETE/PUT.
const qaSenha = "senha12345"

var qaSenhaHash = func() string {
	hash, err := security.HashPassword(qaSenha)
	if err != nil {
		panic(err)
	}
	return string(hash)
}()

const qaCorpoSenha = `{"password":"` + qaSenha + `"}`

type countingWriter struct {
	http.ResponseWriter
	headerCalls int
}

func (w *countingWriter) WriteHeader(code int) {
	w.headerCalls++
	w.ResponseWriter.WriteHeader(code)
}

func qaToken(t *testing.T, id int) string {
	t.Helper()
	tok, err := security.GenerationToken(id, qaSecret)
	if err != nil {
		t.Fatalf("gerando token QA: %v", err)
	}
	return tok
}

func qaMuxDelete(repo *fakeUserRepository) http.Handler {
	h := NewUserHandler(usecase.NewUserUsecase(repo))
	auth := middleware.Authentication(qaSecret, repo)
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v1/users/me", auth(h.DeleteMe))
	mux.HandleFunc("PUT /api/v1/users/me", auth(h.UpdateUser))
	mux.HandleFunc("GET /api/v1/users", h.GetUsers)
	return mux
}

func qaDo(t *testing.T, h http.Handler, method, path, token, body string) (*countingWriter, *httptest.ResponseRecorder) {
	t.Helper()
	var rdr *strings.Reader
	if body != "" {
		rdr = strings.NewReader(body)
	} else {
		rdr = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, rdr)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	cw := &countingWriter{ResponseWriter: rec}
	buffer := cw
	_ = buffer
	h.ServeHTTP(cw, req)
	return cw, rec
}

func TestQA_DeleteMe_Sucesso204(t *testing.T) {
	repo := &fakeUserRepository{passwordHash: qaSenhaHash}
	h := qaMuxDelete(repo)
	cw, rec := qaDo(t, h, http.MethodDelete, "/api/v1/users/me", qaToken(t, 7), qaCorpoSenha)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, esperado 204; corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.deletedID != 7 {
		t.Errorf("deletedID = %d, esperado 7 (id do token)", repo.deletedID)
	}
	if repo.hashID != 7 {
		t.Errorf("PasswordHashByID recebeu id=%d, esperado 7 (id do token)", repo.hashID)
	}
	if cw.headerCalls != 1 {
		t.Errorf("WriteHeader chamado %d vezes, esperado 1", cw.headerCalls)
	}
}

func TestQA_DeleteMe_NaoEncontradoEsperado404(t *testing.T) {
	repo := &fakeUserRepository{passwordHash: qaSenhaHash, deleteErr: domain.ErrNotFound}
	h := qaMuxDelete(repo)
	_, rec := qaDo(t, h, http.MethodDelete, "/api/v1/users/me", qaToken(t, 7), qaCorpoSenha)
	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, esperado 404 (como UpdateUser); corpo: %s", rec.Code, rec.Body.String())
	}
}

func TestQA_DeleteMe_ErroInternoEscreveHeaderUmaVez(t *testing.T) {
	repo := &fakeUserRepository{passwordHash: qaSenhaHash, deleteErr: errors.New("db down")}
	h := qaMuxDelete(repo)
	cw, rec := qaDo(t, h, http.MethodDelete, "/api/v1/users/me", qaToken(t, 7), qaCorpoSenha)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, esperado 500; corpo: %s", rec.Code, rec.Body.String())
	}
	if cw.headerCalls != 1 {
		t.Errorf("WriteHeader chamado %d vezes, esperado 1 (handler nao retorna apos o 500 e tenta escrever 204)", cw.headerCalls)
	}
	if strings.Contains(rec.Body.String(), "db down") {
		t.Errorf("corpo vazou erro interno: %s", rec.Body.String())
	}
}

// Regressão (b9ed195): DELETE /me exige a senha no corpo; senha errada é 403
// e não pode apagar a conta.
func TestQA_DeleteMe_SenhaIncorreta403NaoDeleta(t *testing.T) {
	repo := &fakeUserRepository{passwordHash: qaSenhaHash}
	h := qaMuxDelete(repo)
	_, rec := qaDo(t, h, http.MethodDelete, "/api/v1/users/me", qaToken(t, 7), `{"password":"senha-errada"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, esperado 403 (invalid_password); corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.deletedID != 0 {
		t.Errorf("conta foi deletada com senha incorreta, deletedID=%d", repo.deletedID)
	}
}

func TestQA_DeleteMe_SemCorpo400NaoDeleta(t *testing.T) {
	repo := &fakeUserRepository{passwordHash: qaSenhaHash}
	h := qaMuxDelete(repo)
	_, rec := qaDo(t, h, http.MethodDelete, "/api/v1/users/me", qaToken(t, 7), "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperado 400 (corpo sem password); corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.deletedID != 0 {
		t.Errorf("conta foi deletada sem senha, deletedID=%d", repo.deletedID)
	}
}

func TestQA_DeleteMe_SemToken401(t *testing.T) {
	repo := &fakeUserRepository{}
	h := qaMuxDelete(repo)
	_, rec := qaDo(t, h, http.MethodDelete, "/api/v1/users/me", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401; corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.deletedID != 0 {
		t.Errorf("repo nao deveria ser chamado sem token, deletedID=%d", repo.deletedID)
	}
}

func TestQA_GetUsers_ListaVaziaEhArrayNaoNull(t *testing.T) {
	repo := &fakeUserRepository{users: nil}
	h := qaMuxDelete(repo)
	_, rec := qaDo(t, h, http.MethodGet, "/api/v1/users", "", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200; corpo: %s", rec.Code, rec.Body.String())
	}
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("corpo = %q, esperado [] (array vazio, nao null)", rec.Body.String())
	}
}

func TestQA_GetUsers_ErroUsaEnvelopeEVazaNada(t *testing.T) {
	repo := &fakeUserRepository{getErr: errors.New("segredo-interno-xyz")}
	h := qaMuxDelete(repo)
	_, rec := qaDo(t, h, http.MethodGet, "/api/v1/users", "", "")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, esperado 500; corpo: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "segredo-interno-xyz") {
		t.Errorf("corpo vazou detalhe interno: %s", rec.Body.String())
	}
	var env struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Error.Code != "internal_error" {
		t.Errorf("esperado envelope {error:{code:internal_error}}, obtido: %s (err=%v)", rec.Body.String(), err)
	}
}

func TestQA_UpdateMe_SucessoE404(t *testing.T) {
	repo := &fakeUserRepository{
		userByID:     domain.User{ID: 7, Name: "Antigo", Email: "antigo@example.com", Active: true},
		passwordHash: qaSenhaHash,
		updatedUser:  domain.User{ID: 7, Name: "Novo", Email: "novo@example.com", Phone: "11999998888", Active: true},
	}
	h := qaMuxDelete(repo)
	corpo := `{"name":"Novo","email":"novo@example.com","phone":"11999998888","current_password":"` + qaSenha + `"}`
	_, rec := qaDo(t, h, http.MethodPut, "/api/v1/users/me", qaToken(t, 7), corpo)
	if rec.Code != http.StatusOK {
		t.Fatalf("PUT valido: status = %d, esperado 200; corpo: %s", rec.Code, rec.Body.String())
	}
	repo.updateErr = domain.ErrNotFound
	_, rec = qaDo(t, h, http.MethodPut, "/api/v1/users/me", qaToken(t, 7), corpo)
	if rec.Code != http.StatusNotFound {
		t.Errorf("PUT nao encontrado: status = %d, esperado 404; corpo: %s", rec.Code, rec.Body.String())
	}
}

// Regressão (b9ed195): trocar o e-mail sem a senha atual correta é 403.
func TestQA_UpdateMe_TrocaEmailSenhaAtualErrada403(t *testing.T) {
	repo := &fakeUserRepository{
		userByID:     domain.User{ID: 7, Name: "Antigo", Email: "antigo@example.com", Active: true},
		passwordHash: qaSenhaHash,
		updatedUser:  domain.User{ID: 7, Name: "Novo", Email: "novo@example.com", Active: true},
	}
	h := qaMuxDelete(repo)
	_, rec := qaDo(t, h, http.MethodPut, "/api/v1/users/me", qaToken(t, 7),
		`{"name":"Novo","email":"novo@example.com","phone":"11999998888","current_password":"senha-errada"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, esperado 403 (invalid_password); corpo: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"code":"invalid_password"`) {
		t.Errorf("corpo sem code invalid_password: %s", rec.Body.String())
	}
}

var _ = bytes.MinRead
