package products

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"errors"
	"net/http"
)

func (h *productHandler) GetProductByID(w http.ResponseWriter, r *http.Request){
	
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
	
	product, err := h.productCase.GetProductByID(r.Context(), storeID, r.PathValue("product_id"))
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
		
		shared.LogErroInterno(r.Context(), "products.get_by_id", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	
	responses.JSON(w, http.StatusOK, product)
}