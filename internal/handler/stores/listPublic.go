package stores

import (
	"net/http"

	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
)

// ListPublicStores e publico (sem auth): lojas ativas para a vitrine,
// com filtro opcional ?categoria=<slug|nome>.
func (h *storeHandler) ListPublicStores(w http.ResponseWriter, r *http.Request) {
	out, err := h.storeCase.ListPublicStores(r.Context(), r.URL.Query().Get("categoria"))
	if err != nil {
		shared.LogErroInterno(r.Context(), "stores.list_public", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}
	responses.JSON(w, http.StatusOK, out)
}
