package products

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/products"
	"strings"
	"unicode/utf8"
)

type ProductUseCase struct {
	repo products.Repository
	// uploadDir guarda as fotos enviadas pelo lojista (ver upload.go).
	uploadDir string
}

func NewProductUseCase(repo products.Repository, uploadDir string) *ProductUseCase {
	return &ProductUseCase{repo: repo, uploadDir: uploadDir}
}

type CreateInput struct {
	CategoryID    string
	Name          string
	Description   string
	SKU           string
	PriceCents    int64
	StockQuantity *int
	Images        []string
	Colors        []products.ProductColor
	Sizes         []string
}

func (uc *ProductUseCase) CreateProduct(ctx context.Context, storeID string, in CreateInput) (*products.Product, error) {

	product := &products.Product{
		StoreID:       storeID,
		CategoryID:    strings.TrimSpace(in.CategoryID),
		Name:          strings.TrimSpace(in.Name),
		Description:   strings.TrimSpace(in.Description),
		SKU:           strings.TrimSpace(in.SKU),
		PriceCents:    in.PriceCents,
		StockQuantity: in.StockQuantity,
		Active:        true,
		Images:        in.Images,
		Colors:        in.Colors,
		Sizes:         in.Sizes,
	}

	if err := validateProduct(product); err != nil {
		return nil, err
	}

	if err := uc.repo.CreateProduct(ctx, storeID, product); err != nil {
		return nil, err
	}

	return product, nil
}

func validateProduct(p *products.Product) error {

	if p.CategoryID == "" {
		return &domain.ValidationError{Message: "categoria e obrigatoria"}
	}

	if n := utf8.RuneCountInString(p.Name); n < 2 || n > 120 {
		return &domain.ValidationError{Message: "nome deve ter entre 2 e 120 caracteres"}
	}

	if utf8.RuneCountInString(p.Description) > 2000 {
		return &domain.ValidationError{Message: "descricao deve ter no maximo 2000 caracteres"}
	}

	if len(p.SKU) > 255 {
		return &domain.ValidationError{Message: "sku deve ter no maximo 255 caracteres"}
	}

	if p.PriceCents < 0 {
		return &domain.ValidationError{Message: "preco nao pode ser negativo"}
	}

	if p.StockQuantity != nil && *p.StockQuantity < 0 {
		return &domain.ValidationError{Message: "estoque nao pode ser negativo"}
	}

	if err := normalizeVariations(p); err != nil {
		return err
	}

	return nil
}

// normalizeVariations limpa e valida imagens/cores/tamanhos do lojista.
// Lista nil fica nil (no update, nil = mantem o cadastro atual); lista
// presente e deduplicada sem caixa (primeira ocorrencia vence).
func normalizeVariations(p *products.Product) error {
	if p.Images != nil {
		out := make([]string, 0, len(p.Images))
		for _, url := range p.Images {
			url = strings.TrimSpace(url)
			if url == "" {
				continue
			}
			if len(url) > 2000 {
				return &domain.ValidationError{Message: "url de imagem muito longa"}
			}
			out = append(out, url)
		}
		if len(out) > 20 {
			return &domain.ValidationError{Message: "maximo de 20 imagens por produto"}
		}
		p.Images = out
	}
	if p.Colors != nil {
		out := make([]products.ProductColor, 0, len(p.Colors))
		seen := map[string]bool{}
		for _, c := range p.Colors {
			c.Name = strings.TrimSpace(c.Name)
			c.Hex = strings.TrimSpace(c.Hex)
			c.ImageURL = strings.TrimSpace(c.ImageURL)
			if c.Name == "" {
				return &domain.ValidationError{Message: "cor sem nome"}
			}
			if len(c.Name) > 255 || len(c.Hex) > 9 || len(c.ImageURL) > 2000 {
				return &domain.ValidationError{Message: "cor excede o tamanho permitido"}
			}
			key := strings.ToLower(c.Name)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, c)
		}
		p.Colors = out
	}
	if p.Sizes != nil {
		out := make([]string, 0, len(p.Sizes))
		seen := map[string]bool{}
		for _, s := range p.Sizes {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			if len(s) > 32 {
				return &domain.ValidationError{Message: "tamanho excede o permitido"}
			}
			key := strings.ToLower(s)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, s)
		}
		p.Sizes = out
	}
	return nil
}
