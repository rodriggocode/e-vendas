package stores

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/handler/stores/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	storeusecase "e-vendas/internal/usecase/stores"
	"errors"
	"net/http"
)

type storeHandler struct{
	storeCase *storeusecase.StoreUseCase 
}


func NewStoreHandler(storeCase *storeusecase.StoreUseCase) storeHandler{
	return storeHandler{storeCase: storeCase}
}


func(h *storeHandler)CreateStore(w http.ResponseWriter, r *http.Request){
	
	ownerID, ok := middleware.UserIDFromContext(r.Context())
	
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	
	var req dto.CreateStoreRequest 
	if !shared.DecodeJSON(w, r, &req){
		return
	}
	
	store, err := h.storeCase.CreateStore(r.Context(), ownerID, storeusecase.CreateInput{
		Name: req.Name,
		Description: req.Description,
		WhatsApp: req.WhatsApp,
		City: req.City,
	})
	
	if err != nil{
		var vErr *domain.ValidationError
		if errors.As(err, &vErr){
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		
		if errors.Is(err, domain.ErrConflict){
			responses.ResponseError(w, http.StatusConflict, "conflict", "slug ja cadastrado")
			return
		}
		
		shared.LogErroInterno(r.Context(), "stores.create", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	
	responses.JSON(w, http.StatusCreated, store)
}
