package products

import (
	"net/http"

	"e-vendas/internal/handler/products/dto"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
)

// ListPublicProductsBySlug e publico (sem auth): produtos ativos da loja
// ativa resolvida pelo slug, com categoria, imagens, cores e tamanhos.
func (h *productHandler) ListPublicProductsBySlug(w http.ResponseWriter, r *http.Request) {
	page := atoiOuPadrao(r.URL.Query().Get("page"), 1)
	perPage := atoiOuPadrao(r.URL.Query().Get("per_page"), 20)

	items, total, page, perPage, err := h.productCase.ListPublicProductsBySlug(r.Context(), r.PathValue("slug"), page, perPage)
	if err != nil {
		shared.LogErroInterno(r.Context(), "products.public.list", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, dto.ListProductsResponse{
		Items: items, Page: page, PerPage: perPage, Total: total,
	})
}
