package product_extras

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/product_extras/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	productExtraCase "e-vendas/internal/usecase/product_extras"
)

func (h *productExtraHandler) UpdateProductExtra(w http.ResponseWriter, r *http.Request) {

	ownerID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	storeID, ok := middleware.StoreIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	role, _ := middleware.StoreRoleFromContext(r.Context())
	if role != stores.StoreRoleOwner {
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode editar adicional")
		return
	}

	var req dto.UpdateProductExtraRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	extra, err := h.productExtraCase.UpdateProductExtra(r.Context(), storeID, r.PathValue("product_id"), r.PathValue("extra_id"), productExtraCase.UpdateInput{
		Name: req.Name, PriceCents: req.PriceCents, SortOrder: req.SortOrder, Active: req.Active,
	})

	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}

		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "adicional ja cadastrado neste produto")
			return
		}

		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "adicional nao encontrado")
			return
		}

		shared.LogErroInterno(r.Context(), "product_extras.update", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, extra)
}
