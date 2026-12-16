package stores

import (
	"errors"
	"net/http"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/handler/stores/dto"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

// ListAdminStores e a fila de aprovacao do admin
// (GET /admin/stores?status=pending): so admin da plataforma
// (RequireAdmin na rota). Sem status, lista todas as lojas.
func (h *storeHandler) ListAdminStores(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	out, err := h.storeCase.ListStoresForAdmin(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		var vErr *domain.ValidationError
		if errors.As(err, &vErr) {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
			return
		}
		shared.LogErroInterno(r.Context(), "stores.list_admin", err, adminID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, out)
}

// UpdateStoreStatus aprova/suspende/rejeita a loja
// (PATCH /admin/stores/{store_id}/status): so admin da plataforma.
// Aprovada (active) a loja passa a aparecer no catalogo publico.
func (h *storeHandler) UpdateStoreStatus(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	var req dto.StoreStatusRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	store, err := h.storeCase.UpdateStoreStatus(r.Context(), adminID, r.PathValue("store_id"), req.Status, req.RejectionReason)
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
		shared.LogErroInterno(r.Context(), "stores.update_status", err, adminID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, store)
}

// AdminPauseStore pausa/reabre a loja a pedido do admin
// (PUT /admin/stores/{store_id}/pause): so admin da plataforma.
// Uso principal: lojista que nao pagou — a loja continua no catalogo
// como "loja fechada" (paused=true), mas novos pedidos sao recusados.
func (h *storeHandler) AdminPauseStore(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	var req dto.PauseStoreRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}
	if req.Paused == nil {
		responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", "informe paused (true para pausar, false para reabrir)")
		return
	}

	store, err := h.storeCase.SetStorePaused(r.Context(), adminID, r.PathValue("store_id"), *req.Paused)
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
		shared.LogErroInterno(r.Context(), "stores.admin_pause", err, adminID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, store)
}

// AdminDeleteStore exclui a loja a pedido do admin
// (DELETE /admin/stores/{store_id}): so admin da plataforma — o dono
// NAO apaga a propria loja (decisao do Rodrigo, 2026-12-15). Loja com
// pedidos responde 409 (nesse caso, suspender/pausar).
func (h *storeHandler) AdminDeleteStore(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	err := h.storeCase.DeleteStoreForAdmin(r.Context(), adminID, r.PathValue("store_id"))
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
		if errors.Is(err, domain.ErrConflict) {
			responses.ResponseError(w, http.StatusConflict, "conflict", "loja possui pedidos e nao pode ser apagada; suspenda ou pause")
			return
		}
		shared.LogErroInterno(r.Context(), "stores.admin_delete", err, adminID)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusNoContent, nil)
}
