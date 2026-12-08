package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakeStoreMemberChecker struct {
	role       string
	exists     bool
	err        error
	called     bool
	gotUserID  int
	gotStoreID string
}

func (f *fakeStoreMemberChecker) Membership(ctx context.Context, userID int, storeID string) (string, bool, error) {
	f.called = true
	f.gotUserID = userID
	f.gotStoreID = storeID
	return f.role, f.exists, f.err
}

const storeIDDeTeste = "3f6d8a2e-1234-4abc-8def-0123456789ab"
const rotaStoreDeTeste = "GET /api/v1/stores/{store_id}/produtos"

func muxStoreDeTeste(checker StoreMemberChecker) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(rotaStoreDeTeste, RequireStoreMember(checker)(func(w http.ResponseWriter, r *http.Request) {
		storeID, _ := StoreIDFromContext(r.Context())
		role, _ := StoreRoleFromContext(r.Context())
		w.Header().Set("X-Store-ID", storeID)
		w.Header().Set("X-Store-Role", role)
		w.WriteHeader(http.StatusOK)
	}))
	return mux
}

func reqStoreDeTeste(t *testing.T, h http.Handler, userID int, storeID string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/stores/"+storeID+"/produtos", nil)
	if userID > 0 {
		req = req.WithContext(context.WithValue(req.Context(), ctxKey{}, userID))
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestRequireStoreMember_MembroAcessaEContextoTemLojaEPapel(t *testing.T) {
	fake := &fakeStoreMemberChecker{role: "owner", exists: true}
	h := muxStoreDeTeste(fake)

	w := reqStoreDeTeste(t, h, 7, storeIDDeTeste)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200; corpo: %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("X-Store-ID"); got != storeIDDeTeste {
		t.Errorf("store_id no contexto = %q, esperado %q", got, storeIDDeTeste)
	}
	if got := w.Header().Get("X-Store-Role"); got != "owner" {
		t.Errorf("papel no contexto = %q, esperado owner", got)
	}
	if !fake.called || fake.gotUserID != 7 || fake.gotStoreID != storeIDDeTeste {
		t.Errorf("checker recebeu userID=%d storeID=%q (chamado=%v)", fake.gotUserID, fake.gotStoreID, fake.called)
	}
}

func TestRequireStoreMember_NaoMembroRetorna403(t *testing.T) {
	fake := &fakeStoreMemberChecker{role: "", exists: true}
	h := muxStoreDeTeste(fake)

	w := reqStoreDeTeste(t, h, 7, storeIDDeTeste)

	if w.Code != http.StatusForbidden {
		t.Fatalf("status = %d, esperado 403; corpo: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "forbidden") {
		t.Errorf("corpo = %s, esperado código forbidden", w.Body.String())
	}
}

func TestRequireStoreMember_LojaInexistenteRetorna404(t *testing.T) {
	fake := &fakeStoreMemberChecker{role: "", exists: false}
	h := muxStoreDeTeste(fake)

	w := reqStoreDeTeste(t, h, 7, storeIDDeTeste)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, esperado 404; corpo: %s", w.Code, w.Body.String())
	}
}

func TestRequireStoreMember_SemUserIDRetorna401SemConsultar(t *testing.T) {
	fake := &fakeStoreMemberChecker{role: "owner", exists: true}
	h := muxStoreDeTeste(fake)

	w := reqStoreDeTeste(t, h, 0, storeIDDeTeste)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401; corpo: %s", w.Code, w.Body.String())
	}
	if fake.called {
		t.Error("checker não deveria ser consultado sem user_id no contexto")
	}
}

func TestRequireStoreMember_StoreIDInvalidoRetorna400SemConsultar(t *testing.T) {
	fake := &fakeStoreMemberChecker{role: "owner", exists: true}
	h := muxStoreDeTeste(fake)

	w := reqStoreDeTeste(t, h, 7, "nao-e-um-uuid")

	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, esperado 400; corpo: %s", w.Code, w.Body.String())
	}
	if fake.called {
		t.Error("checker não deveria ser consultado com store_id malformado")
	}
}

// DEV-54/DEV-30: erro do checker vira 500 genérico e o log não carrega a
// mensagem do erro de baixo nível.
func TestRequireStoreMember_ErroDoCheckerRetorna500SemVazar(t *testing.T) {
	buf := capturarSlogJSON(t)

	segredo := "hash-sentinel-dev30-nao-vaza"
	fake := &fakeStoreMemberChecker{err: errors.New("falha de banco com " + segredo)}
	h := muxStoreDeTeste(fake)

	w := reqStoreDeTeste(t, h, 7, storeIDDeTeste)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, esperado 500; corpo: %s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), segredo) {
		t.Errorf("resposta vazou segredo: %s", w.Body.String())
	}
	if strings.Contains(buf.String(), segredo) {
		t.Errorf("log vazou segredo: %s", buf.String())
	}
	if !strings.Contains(buf.String(), "stores.membership") {
		t.Errorf("log deveria conter a operação: %s", buf.String())
	}
}

func TestUUIDValido(t *testing.T) {
	validos := []string{
		"3f6d8a2e-1234-4abc-8def-0123456789ab",
		"3F6D8A2E-1234-4ABC-8DEF-0123456789AB",
		"3f6d8a2e12344abc8def0123456789ab",
	}
	invalidos := []string{"", "abc", "nao-e-um-uuid", "3f6d8a2e-1234-4abc-8def-0123456789ag", "3f6d8a2e_1234_4abc_8def_0123456789ab"}
	for _, s := range validos {
		if !uuidValido(s) {
			t.Errorf("uuidValido(%q) = false, esperado true", s)
		}
	}
	for _, s := range invalidos {
		if uuidValido(s) {
			t.Errorf("uuidValido(%q) = true, esperado false", s)
		}
	}
}
