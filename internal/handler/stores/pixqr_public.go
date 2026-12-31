package stores

import (
	"errors"
	"net/http"
	"strconv"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/responses"
)

type pixQRPublicResponse struct {
	BRCode      string `json:"br_code"`
	PixKeyType  string `json:"pix_key_type"`
	AmountCents *int64 `json:"amount_cents,omitempty"`
}

// GetStorePixQRPublic devolve o BR Code estatico da chave Pix da loja
// para o checkout do cliente (publico, sem auth). Nao expoe a chave em
// texto; o front renderiza o QR a partir do br_code.
func (h *storeHandler) GetStorePixQRPublic(w http.ResponseWriter, r *http.Request) {
	storeID := r.PathValue("store_id")
	if storeID == "" {
		responses.ResponseError(w, http.StatusBadRequest, "bad_request", "store_id obrigatorio")
		return
	}

	var amountCents *int64
	if raw := r.URL.Query().Get("amount_cents"); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", "amount_cents invalido")
			return
		}
		amountCents = &v
	}

	result, err := h.storeCase.StorePixQRPublic(r.Context(), storeID, amountCents)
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
		shared.LogErroInterno(r.Context(), "stores.pixqr_public", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, pixQRPublicResponse{
		BRCode:      result.BRCode,
		PixKeyType:  result.PixKeyType,
		AmountCents: result.AmountCents,
	})
}
