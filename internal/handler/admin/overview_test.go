package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"e-vendas/internal/domain/admin"
	"e-vendas/internal/middleware"
	"e-vendas/internal/security"
	usecaseAdmin "e-vendas/internal/usecase/admin"
)

type fakeAdminRepo struct {
	overview *admin.Overview
	err      error
}

func (f *fakeAdminRepo) GetOverview(ctx context.Context) (*admin.Overview, error) {
	return f.overview, f.err
}

type fakeChecker struct{ admin bool }

func (f fakeChecker) IsActive(ctx context.Context, id int) (bool, error) { return true, nil }
func (f fakeChecker) IsActiveAdmin(ctx context.Context, id int) (bool, error) {
	return f.admin, nil
}

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func muxOverview(repo *fakeAdminRepo, isAdmin bool) http.Handler {
	h := NewAdminHandler(usecaseAdmin.NewAdminUseCase(repo))
	checker := fakeChecker{admin: isAdmin}
	auth := middleware.Authentication(testSecret, checker)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/admin/overview", auth(middleware.RequireAdmin(checker)(h.GetOverview)))
	return mux
}

func tokenDe(t *testing.T, id int) string {
	t.Helper()
	tok, err := security.GenerationToken(id, testSecret)
	if err != nil {
		t.Fatalf("gerando token: %v", err)
	}
	return tok
}

func doOverview(t *testing.T, h http.Handler, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/overview", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestGetOverview_SucessoFormatoDoContrato(t *testing.T) {
	repo := &fakeAdminRepo{overview: &admin.Overview{
		Stores:     admin.StoreCounts{Pending: 2, Active: 5, Suspended: 1, Rejected: 3, Total: 11},
		Categories: admin.CategoryCounts{Active: 4, Total: 6},
		Products:   admin.ProductCounts{Total: 42},
		Orders:     admin.OrderCounts{Total: 17},
		Users:      admin.UserCounts{Total: 99},
	}}
	rec := doOverview(t, muxOverview(repo, true), tokenDe(t, 1))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, esperado 200; corpo: %s", rec.Code, rec.Body.String())
	}

	var got admin.Overview
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("JSON invalido: %v (%s)", err, rec.Body.String())
	}
	if got != *repo.overview {
		t.Errorf("overview = %+v, esperado %+v", got, *repo.overview)
	}

	// O front espera exatamente estas chaves (nomes do contrato).
	var raw map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	for _, chave := range []string{"stores", "categories", "products", "orders", "users"} {
		if _, ok := raw[chave]; !ok {
			t.Errorf("faltou a chave %q no JSON: %s", chave, rec.Body.String())
		}
	}
	stores, _ := raw["stores"].(map[string]any)
	for _, chave := range []string{"pending", "active", "suspended", "rejected", "total"} {
		if _, ok := stores[chave]; !ok {
			t.Errorf("faltou stores.%s no JSON: %s", chave, rec.Body.String())
		}
	}
}

func TestGetOverview_ErroInterno500SemVazar(t *testing.T) {
	repo := &fakeAdminRepo{err: errors.New("segredo-interno")}
	rec := doOverview(t, muxOverview(repo, true), tokenDe(t, 1))
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, esperado 500; corpo: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "segredo-interno") {
		t.Errorf("corpo vazou detalhe interno: %s", rec.Body.String())
	}
}

func TestGetOverview_SemSerAdmin403(t *testing.T) {
	repo := &fakeAdminRepo{overview: &admin.Overview{}}
	rec := doOverview(t, muxOverview(repo, false), tokenDe(t, 2))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, esperado 403; corpo: %s", rec.Code, rec.Body.String())
	}
}

func TestGetOverview_SemToken401(t *testing.T) {
	repo := &fakeAdminRepo{overview: &admin.Overview{}}
	rec := doOverview(t, muxOverview(repo, true), "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401; corpo: %s", rec.Code, rec.Body.String())
	}
}
