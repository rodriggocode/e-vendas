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
	
	store, err := h.storeCase.GetStoreByID(r.Context(), ownerID, storeID)
	if err != nil{
		if errors.Is(err, domain.ErrNotFound){
			responses.ResponseError(w, http.StatusNotFound, "not_found", "loja não encontrada")
			return
		}

		if errors.Is(err, domain.ErrForbidden){
			responses.ResponseError(w, http.StatusForbidden, "forbidden", "acesso negado")
			return
		}
		
		shared.LogErroInterno(r.Context(), "stores.get_by_id", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	// Dados de pagamento e endereco completo sao do dono: membro com
	// outro papel (staff) recebe a loja sem pix_key/pix_key_type/
	// payment_instructions/endereco (os tags omitempty somem com o JSON).
	role, _ := middleware.StoreRoleFromContext(r.Context())
	if role != stores.StoreRoleOwner {
		store.PixKey = ""
		store.PixKeyType = ""
		store.PaymentInstructions = ""
		store.AddressLine = ""
		store.Neighborhood = ""
	}
	
	responses.JSON(w, http.StatusOK, store)
}