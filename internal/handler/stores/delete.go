package stores

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"errors"
	"net/http"
)



func(h *storeHandler)DeleteStore(w http.ResponseWriter, r *http.Request){

	ownerID, ok := middleware.UserIDFromContext(r.Context())
	
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	
	role, _ := middleware.StoreRoleFromContext(r.Context())
	if role != stores.StoreRoleOwner{
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode apagar a loja")
		return
	}
	
	storeID, _ := middleware.StoreIDFromContext(r.Context())
	
	err := h.storeCase.DeleteStore(r.Context(), storeID)
	if err != nil{
		if errors.Is(err, domain.ErrNotFound){
			responses.ResponseError(w, http.StatusNotFound, "not_found", "loja não encontrada")
			return
		}
		
		if errors.Is(err, domain.ErrConflict){
			responses.ResponseError(w, http.StatusConflict, "conflict", "loja possui produtos ou pedidos e não pode ser apagada")
			return
		}
		
		shared.LogErroInterno(r.Context(), "store.delete", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	
	responses.JSON(w, http.StatusNoContent, nil)
	
}