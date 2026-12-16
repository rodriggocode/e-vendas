package stores

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/handler/stores/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// UpdateStorePause e o endpoint do switch "loja aberta/fechada"
// (PUT /stores/{store_id}/pause): so o dono, com RequireStoreMember na
// rota. Pausada, a loja segue no catalogo com paused=true, mas novos
// pedidos sao recusados no backend.
func (h *storeHandler) UpdateStorePause(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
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
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode abrir ou fechar a loja")
		return
	}

	var req dto.PauseStoreRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}
	if req.Paused == nil {
		responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", "informe paused (true para fechar, false para abrir)")
		return
	}

	store, err := h.storeCase.SetStorePaused(r.Context(), userID, storeID, *req.Paused)
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		if errors.Is(err, domain.ErrNotFound) {
			responses.ResponseError(w, http.StatusNotFound, "not_found", "loja nao encontrada")
			return
		}
		shared.LogErroInterno(r.Context(), "stores.pause", err, userID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, store)
}
