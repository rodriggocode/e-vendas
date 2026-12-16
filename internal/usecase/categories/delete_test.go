package categories

import (
	"context"
	"errors"
	"testing"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/categories"
)

// fakeRepoDelete so implementa o que o DeleteCategory usa; o resto e stub.
type fakeRepoDelete struct {
	category      *categories.Category
	getErr        error
	products      int64
	subcategories int64
	countErr      error
	deletedID     string
	deleteErr     error
}

func (f *fakeRepoDelete) CreateCategory(ctx context.Context, c *categories.Category) error {
	return nil
}
func (f *fakeRepoDelete) GetCategoryByID(ctx context.Context, id string) (*categories.Category, error) {
	return f.category, f.getErr
}
func (f *fakeRepoDelete) ListCategories(ctx context.Context) ([]categories.Category, error) {
	return nil, nil
}
func (f *fakeRepoDelete) ListActiveCategories(ctx context.Context) ([]categories.Category, error) {
	return nil, nil
}
func (f *fakeRepoDelete) UpdateCategory(ctx context.Context, id string, c *categories.Category) error {
	return nil
}
func (f *fakeRepoDelete) DeleteCategory(ctx context.Context, id string) error {
	f.deletedID = id
	return f.deleteErr
}
func (f *fakeRepoDelete) CountCategoryReferences(ctx context.Context, id string) (int64, int64, error) {
	return f.products, f.subcategories, f.countErr
}

func ucComRepo(f *fakeRepoDelete) *CategoryUseCase {
	return NewCategoryUseCase(f)
}

func TestDeleteCategory_SucessoSemFilhos(t *testing.T) {
	repo := &fakeRepoDelete{category: &categories.Category{ID: "cat-1", Name: "Lanches"}}
	err := ucComRepo(repo).DeleteCategory(context.Background(), "cat-1")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if repo.deletedID != "cat-1" {
		t.Errorf("deletedID = %q, esperado cat-1", repo.deletedID)
	}
}

func TestDeleteCategory_ComProdutosBloqueia(t *testing.T) {
	repo := &fakeRepoDelete{
		category: &categories.Category{ID: "cat-1"},
		products: 3,
	}
	err := ucComRepo(repo).DeleteCategory(context.Background(), "cat-1")
	if !errors.Is(err, categories.ErrCategoryHasProducts) {
		t.Fatalf("erro = %v, esperado ErrCategoryHasProducts", err)
	}
	if repo.deletedID != "" {
		t.Error("nao deveria apagar categoria com produtos")
	}
}

func TestDeleteCategory_ComSubcategoriasBloqueia(t *testing.T) {
	repo := &fakeRepoDelete{
		category:      &categories.Category{ID: "cat-1"},
		subcategories: 2,
	}
	err := ucComRepo(repo).DeleteCategory(context.Background(), "cat-1")
	if !errors.Is(err, categories.ErrCategoryHasSubcategories) {
		t.Fatalf("erro = %v, esperado ErrCategoryHasSubcategories", err)
	}
	if repo.deletedID != "" {
		t.Error("nao deveria apagar categoria com subcategorias")
	}
}

func TestDeleteCategory_NaoEncontrada(t *testing.T) {
	repo := &fakeRepoDelete{getErr: domain.ErrNotFound}
	err := ucComRepo(repo).DeleteCategory(context.Background(), "cat-x")
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("erro = %v, esperado ErrNotFound", err)
	}
	if repo.deletedID != "" {
		t.Error("nao deveria apagar categoria inexistente")
	}
}
