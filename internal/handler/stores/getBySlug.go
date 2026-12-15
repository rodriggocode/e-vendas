package stores

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
)

// GetStoreBySlug e publico (sem auth): so loja ativa, resolvida pelo slug.
func (h *storeHandler) GetStoreBySlug(w http.ResponseWriter, r *http.Request) {
	store, err := h.storeCase.GetStoreBySlug(r.Context(), r.PathValue("slug"))
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "loja nao encontrada")
			return
		}
		shared.LogErroInterno(r.Context(), "stores.get_by_slug", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	// Visao publica: nunca a loja inteira (pix_key e dados internos
	// nao saem sem auth).
	responses.JSON(w, http.StatusOK, store.Public())
}
