package stores

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"errors"
	"net/http"
)

func (h *storeHandler) GetStoreByID(w http.ResponseWriter, r *http.Request){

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
	
	store, err := h.storeCase.GetStoreByID(r.Context(), storeID)
	if err != nil{
		if errors.Is(err, domain.ErrNotFound){
			responses.ResponseError(w, http.StatusNotFound, "not_found", "loja não encontrada")
			return
		}
		
		shared.LogErroInterno(r.Context(), "stores.get_by_id", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	
	responses.JSON(w, http.StatusOK, store)
}