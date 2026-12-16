package customers

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/customers/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	customerCase "e-vendas/internal/usecase/customers"
)

type customerHandler struct {
	customerCase *customerCase.CustomerUseCase
}

func NewCustomerHandler(customerCase *customerCase.CustomerUseCase) customerHandler {
	return customerHandler{customerCase: customerCase}
}

func (h *customerHandler) CreateCustomer(w http.ResponseWriter, r *http.Request) {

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
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode cadastrar cliente")
		return
	}

	var req dto.CreateCustomerRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	customer, err := h.customerCase.CreateCustomer(r.Context(), storeID, customerCase.CreateInput{
		Name: req.Name, Phone: req.Phone, Email: req.Email, CpfCnpj: req.CpfCnpj,
	})

	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}

		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "cliente ja cadastrado nesta loja (email, telefone ou documento)")
			return
		}

		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "loja nao encontrada")
			return
		}

		shared.LogErroInterno(r.Context(), "customers.create", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusCreated, customer)
}
