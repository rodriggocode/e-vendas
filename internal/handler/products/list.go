package products

import (
	"e-vendas/internal/handler/products/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"net/http"
	"strconv"
)

func atoiOuPadrao(s string, padrao int) int {
	if v, err := strconv.Atoi(s); err == nil{
		return v
	}
	
	return padrao
}


func(h *productHandler) ListProducts(w http.ResponseWriter, r *http.Request){
	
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
	
	page := atoiOuPadrao(r.URL.Query().Get("page"), 1)
	perPage := atoiOuPadrao(r.URL.Query().Get("per_page"), 20)
	search := r.URL.Query().Get("search")
	
	items, total, page, perPage, err := h.productCase.ListProducts(r.Context(), storeID, page, perPage, search)
	if err != nil{
		shared.LogErroInterno(r.Context(),"products.list", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	
	
	responses.JSON(w, http.StatusOK, dto.ListProductsResponse{
		Items: items, Page: page, PerPage: perPage, Total: total,
	})
}