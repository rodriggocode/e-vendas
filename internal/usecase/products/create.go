package products

import (
	"context"
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/products"
	"strings"
	"unicode/utf8"
)

type ProductUseCase struct{
	repo products.Repository
}

func NewProductUseCase(repo products.Repository) *ProductUseCase{
	return &ProductUseCase{repo:repo}
}

type CreateInput struct{
	CategoryID string 
	Name string 
	Description string 
	SKU string 
	PriceCents int64
	StockQuantity *int
} 


func(uc *ProductUseCase)CreateProduct(ctx context.Context, storeID string, in CreateInput)(*products.Product, error){
	
	product := &products.Product{
		StoreID: storeID, 
		CategoryID: strings.TrimSpace(in.CategoryID),
		Name: strings.TrimSpace(in.Name), 
		Description: strings.TrimSpace(in.Description),
		SKU: strings.TrimSpace(in.SKU), 
		PriceCents: in.PriceCents,
		StockQuantity: in.StockQuantity,
		Active: true,
	}
	
	if err := validateProduct(product); err != nil{
		return nil, err
	}
	
	if err := uc.repo.CreateProduct(ctx, storeID, product); err != nil{
		return nil, err
	}
	
	
	return product, nil
}

func validateProduct(p *products.Product) error{

	if p.CategoryID == ""{
		return &domain.ValidationError{Message: "categoria e obrigatoria"}
	}

	if n := utf8.RuneCountInString(p.Name); n < 2 || n > 120{
		return &domain.ValidationError{Message: "nome deve ter entre 2 e 120 caracteres"}
	}
	
	if utf8.RuneCountInString(p.Description) > 2000 {
		return &domain.ValidationError{Message: "descricao deve ter no maximo 2000 caracteres"}
	}
	
	if len(p.SKU) > 255{
		return &domain.ValidationError{Message: "sku deve ter no maximo 255 caracteres"}
	}
	
	if p.PriceCents < 0 {
		return &domain.ValidationError{Message: "preco nao pode ser negativo"}
	}
	
	if p.StockQuantity != nil && *p.StockQuantity < 0{
		return &domain.ValidationError{Message: "estoque nao pode ser negativo"}
	}
	
	return nil
}