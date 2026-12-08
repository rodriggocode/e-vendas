package router

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// Testes QA (Bruna, 2026-12-07) da rota nova GET /api/v1/users/me contra
// PostgreSQL real. Reaproveita os helpers de qa_bruna_test.go (mesmo pacote).
// Sem DATABASE_URL/SECRET_KEY, qaAmbiente pula o teste.

func TestQA_Banco_GetMeFluxoCompleto(t *testing.T) {
	h, pool := qaAmbiente(t)
	email := qaRegistrar(t, h, "qa.getme")
	t.Cleanup(func() { limparUsuarioDeFiacao(t, pool, email) })
	token := qaTokenDe(t, h, email)

	// 1) Perfil do proprio usuario logado.
	w := qaReq(t, h, http.MethodGet, "/api/v1/users/me", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /me valido: status=%d esperado 200 corpo=%s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "password") {
		t.Errorf("GET /me vazou campo de senha: %s", w.Body.String())
	}
	var me map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &me); err != nil {
		t.Fatalf("GET /me: JSON invalido: %v (%s)", err, w.Body.String())
	}
	if me["email"] != email || me["name"] != "QA Bruna" || me["phone"] != "11999998888" || me["active"] != true {
		t.Errorf("GET /me DTO = %v, esperado nome/email/phone do registro e active=true", me)
	}

	// 2) Sem token e com token lixo: 401.
	if w := qaReq(t, h, http.MethodGet, "/api/v1/users/me", "", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("GET /me sem token: status=%d esperado 401 corpo=%s", w.Code, w.Body.String())
	}
	if w := qaReq(t, h, http.MethodGet, "/api/v1/users/me", "token-lixo", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("GET /me token invalido: status=%d esperado 401 corpo=%s", w.Code, w.Body.String())
	}

	// 3) Deleta a conta (204, exige a senha) e o token deixa de valer: o
	//    Authentication (IsActive) responde 401 antes do handler.
	if w := qaReq(t, h, http.MethodDelete, "/api/v1/users/me", token, `{"password":"senha12345"}`); w.Code != http.StatusNoContent {
		t.Fatalf("DELETE /me: status=%d esperado 204 corpo=%s", w.Code, w.Body.String())
	}
	if w := qaReq(t, h, http.MethodGet, "/api/v1/users/me", token, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("GET /me apos delete: status=%d esperado 401 (token invalidado pelo soft-delete) corpo=%s", w.Code, w.Body.String())
	}
	// 4) Regressao F2: segundo DELETE tambem e 401 pelo mesmo motivo.
	if w := qaReq(t, h, http.MethodDelete, "/api/v1/users/me", token, `{"password":"senha12345"}`); w.Code != http.StatusUnauthorized {
		t.Errorf("segundo DELETE /me: status=%d esperado 401 corpo=%s", w.Code, w.Body.String())
	}
}

func TestQA_Banco_GetMeSemTelefone(t *testing.T) {
	h, pool := qaAmbiente(t)
	email := emailDeFiacao(t, "qa.getme.semfone")
	t.Cleanup(func() { limparUsuarioDeFiacao(t, pool, email) })

	corpo := corpoJSON(t, map[string]any{
		"name": "QA Sem Fone", "email": email, "password": "senha12345",
	})
	if w := enviarRegistro(t, h, "application/json", corpo); w.Code != http.StatusCreated {
		t.Fatalf("setup register sem telefone: status=%d corpo=%s", w.Code, w.Body.String())
	}
	token := qaTokenDe(t, h, email)

	w := qaReq(t, h, http.MethodGet, "/api/v1/users/me", token, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /me sem telefone: status=%d esperado 200 corpo=%s", w.Code, w.Body.String())
	}
	var me map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &me); err != nil {
		t.Fatalf("GET /me sem telefone: JSON invalido: %v", err)
	}
	if me["phone"] != "" {
		t.Errorf("phone = %v, esperado \"\" (NULL no banco vira string vazia)", me["phone"])
	}
}
