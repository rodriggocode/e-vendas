package products

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/products/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	productCase "e-vendas/internal/usecase/products"
	"errors"
	"net/http"
)

func (h *productHandler) UpdateProduct(w http.ResponseWriter, r *http.Request){
	
	ownerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	
	storeID, ok := middleware.StoreIDFromContext(r.Context())
	if !ok{
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	
	role, _ := middleware.StoreRoleFromContext(r.Context())
	if role != stores.StoreRoleOwner{
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode editar produto")
		return	
	}
	
	var req dto.UpdateProductRequest 
	if !shared.DecodeJSON(w, r, &req){
		return
	}
	
	product, err := h.productCase.UpdateProduct(r.Context(), storeID, r.PathValue("product_id"), productCase.UpdateInput{
		CategoryID: req.CategoryID, Name: req.Name, Description: req.Description,
		SKU: req.SKU, PriceCents: req.PriceCents, StockQuantity: req.StockQuantity, Active: req.Active,
		Images: req.Images, Colors: dto.ToDomainColors(req.Colors), Sizes: req.Sizes,
	})
	
	
	if err != nil{
		var vErr *domain.ValidationError 
		
		if errors.As(err, &vErr){
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		
		if errors.Is(err, domain.ErrConflict){
			responses.ResponseError(w, http.StatusConflict, "conflict", "sku ja cadastrado nesta loja")
			return
		}
		
		if errors.Is(err, domain.ErrNotFound){
			responses.ResponseError(w, http.StatusNotFound, "not_found", "produto nao encontrado")
			return
		}
		
		shared.LogErroInterno(r.Context(), "products.update", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	
	responses.JSON(w, http.StatusOK, product)
}