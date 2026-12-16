package stores

import (
	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/handler/stores/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	"e-vendas/internal/domain/stores"
	storeusecase "e-vendas/internal/usecase/stores"
	"errors"
	"log/slog"
	"net/http"
)



func(h *storeHandler)UpdateStore(w http.ResponseWriter, r *http.Request){
	
	storeID, ok := middleware.StoreIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}
	
	role, _ := middleware.StoreRoleFromContext(r.Context())
	if role != stores.StoreRoleOwner{
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode editar a loja")
		return
	}
	
	var req dto.UpdateStoreRequest 
	if !shared.DecodeJSON(w, r, &req){
		return
	}

	// Auditoria: o update generico ainda aceita a chave Pix (compat com
	// o front atual); registra quem mexeu, nunca o valor da chave.
	if req.PixKey != "" {
		userID, _ := middleware.UserIDFromContext(r.Context())
		slog.InfoContext(r.Context(), "auditoria: chave Pix alterada via update generico da loja",
			"op", "stores.update.pix", "user_id", userID, "store_id", storeID)
	}
	
	store, err := h.storeCase.UpdateStore(r.Context(), storeID, storeusecase.UpdateInput{
		Name:                   req.Name,
		Description:            req.Description,
		WhatsApp:               req.WhatsApp,
		AddressLine:            req.AddressLine,
		Neighborhood:           req.Neighborhood,
		City:                   req.City,
		LogoURL:                req.LogoURL,
		AcceptsPickup:          req.AcceptsPickup,
		AcceptsDelivery:        req.AcceptsDelivery,
		AcceptedPaymentMethods: req.AcceptedPaymentMethods,
		PixKey:                 req.PixKey,
		PixKeyType:             req.PixKeyType,
	})
	
	if err != nil{
		var vErr *domain.ValidationError
		if errors.As(err, &vErr){
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		
		shared.LogErroInterno(r.Context(), "stores.update", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	
	responses.JSON(w, http.StatusOK, store)
}