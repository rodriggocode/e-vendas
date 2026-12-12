package products

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"errors"
	"net/http"
)







func(h *productHandler) DeleteProduct(w http.ResponseWriter, r *http.Request){
	
	ownerID, ok := middleware.UserIDFromContext(r.Context())
	
	if !ok{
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
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode apagar produto")
		return
	}

	
	err := h.productCase.DeleteProduct(r.Context(), storeID, r.PathValue("product_id"))
	
	if err != nil{
		var vErr *domain.ValidationError
		if errors.As(err, &vErr){
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		
		if errors.Is(err, domain.ErrNotFound){
			responses.ResponseError(w, http.StatusNotFound, "not_found", "produto nao encontrado")
			return
		}
		
		
		if errors.Is(err, domain.ErrConflict){
			responses.ResponseError(w, http.StatusConflict, "conflict", "produto possui pedidos e nao pode ser apagado; desative com active=false")
			return
		}
		shared.LogErroInterno(r.Context(), "products.delete", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
		
	}
	
	responses.JSON(w, http.StatusNoContent, nil)
}