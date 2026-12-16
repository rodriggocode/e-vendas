package categories

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/categories"
	"e-vendas/internal/middleware"
	"e-vendas/internal/security"
	usecaseCategories "e-vendas/internal/usecase/categories"
)

// --- fakes -----------------------------------------------------------------

type fakeCategoryRepo struct {
	category      *categories.Category
	getErr        error
	products      int64
	subcategories int64
	deletedID     string
}

func (f *fakeCategoryRepo) CreateCategory(ctx context.Context, c *categories.Category) error {
	return nil
}
func (f *fakeCategoryRepo) GetCategoryByID(ctx context.Context, id string) (*categories.Category, error) {
	return f.category, f.getErr
}
func (f *fakeCategoryRepo) ListCategories(ctx context.Context) ([]categories.Category, error) {
	return nil, nil
}
func (f *fakeCategoryRepo) ListActiveCategories(ctx context.Context) ([]categories.Category, error) {
	return nil, nil
}
func (f *fakeCategoryRepo) UpdateCategory(ctx context.Context, id string, c *categories.Category) error {
	return nil
}
func (f *fakeCategoryRepo) DeleteCategory(ctx context.Context, id string) error {
	f.deletedID = id
	return nil
}
func (f *fakeCategoryRepo) CountCategoryReferences(ctx context.Context, id string) (int64, int64, error) {
	return f.products, f.subcategories, nil
}

type fakeChecker struct{ admin bool }

func (f fakeChecker) IsActive(ctx context.Context, id int) (bool, error) { return true, nil }
func (f fakeChecker) IsActiveAdmin(ctx context.Context, id int) (bool, error) {
	return f.admin, nil
}

// --- setup -------------------------------------------------------------------

var testSecret = []byte("0123456789abcdef0123456789abcdef")

func muxDelete(repo *fakeCategoryRepo, admin bool) http.Handler {
	h := NewCategoryHandler(usecaseCategories.NewCategoryUseCase(repo))
	checker := fakeChecker{admin: admin}
	auth := middleware.Authentication(testSecret, checker)
	mux := http.NewServeMux()
	mux.HandleFunc("DELETE /api/v1/admin/categories/{id}", auth(middleware.RequireAdmin(checker)(h.DeleteCategory)))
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

func doDelete(t *testing.T, h http.Handler, id, token string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/admin/categories/"+id, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// --- testes ------------------------------------------------------------------

func TestDeleteCategoryHandler_Sucesso204(t *testing.T) {
	repo := &fakeCategoryRepo{category: &categories.Category{ID: "cat-1"}}
	rec := doDelete(t, muxDelete(repo, true), "cat-1", tokenDe(t, 1))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, esperado 204; corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.deletedID != "cat-1" {
		t.Errorf("deletedID = %q, esperado cat-1", repo.deletedID)
	}
}

func TestDeleteCategoryHandler_ComProdutos409(t *testing.T) {
	repo := &fakeCategoryRepo{category: &categories.Category{ID: "cat-1"}, products: 2}
	rec := doDelete(t, muxDelete(repo, true), "cat-1", tokenDe(t, 1))
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, esperado 409; corpo: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "possui produtos") {
		t.Errorf("corpo sem motivo de produtos: %s", rec.Body.String())
	}
	if repo.deletedID != "" {
		t.Error("nao deveria apagar categoria com produtos")
	}
}

func TestDeleteCategoryHandler_ComSubcategorias409(t *testing.T) {
	repo := &fakeCategoryRepo{category: &categories.Category{ID: "cat-1"}, subcategories: 1}
	rec := doDelete(t, muxDelete(repo, true), "cat-1", tokenDe(t, 1))
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, esperado 409; corpo: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "subcategorias") {
		t.Errorf("corpo sem motivo de subcategorias: %s", rec.Body.String())
	}
}

func TestDeleteCategoryHandler_NaoEncontrada404(t *testing.T) {
	repo := &fakeCategoryRepo{getErr: domain.ErrNotFound}
	rec := doDelete(t, muxDelete(repo, true), "cat-x", tokenDe(t, 1))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, esperado 404; corpo: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteCategoryHandler_SemSerAdmin403(t *testing.T) {
	repo := &fakeCategoryRepo{category: &categories.Category{ID: "cat-1"}}
	rec := doDelete(t, muxDelete(repo, false), "cat-1", tokenDe(t, 2))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, esperado 403; corpo: %s", rec.Code, rec.Body.String())
	}
	if repo.deletedID != "" {
		t.Error("nao-admin nao deveria apagar categoria")
	}
}

func TestDeleteCategoryHandler_SemToken401(t *testing.T) {
	repo := &fakeCategoryRepo{category: &categories.Category{ID: "cat-1"}}
	rec := doDelete(t, muxDelete(repo, true), "cat-1", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, esperado 401; corpo: %s", rec.Code, rec.Body.String())
	}
}
