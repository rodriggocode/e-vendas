package products

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/products/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	productCase "e-vendas/internal/usecase/products"
)

type productHandler struct {
	productCase *productCase.ProductUseCase
}

func NewProductHandler(productCase *productCase.ProductUseCase) productHandler {
	return productHandler{productCase: productCase}
}

func (h *productHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {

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
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode criar produto")
		return
	}

	var req dto.CreateProductRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	product, err := h.productCase.CreateProduct(r.Context(), storeID, productCase.CreateInput{
		CategoryID: req.CategoryID, Name: req.Name, Description: req.Description,
		SKU: req.SKU, PriceCents: req.PriceCents, StockQuantity: req.StockQuantity,
		Images: req.Images, Colors: dto.ToDomainColors(req.Colors), Sizes: req.Sizes,
	})

	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}

		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "sku ja cadastrado nesta loja")
			return
		}

		shared.LogErroInterno(r.Context(), "products.create", err, ownerID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusCreated, product)

}
