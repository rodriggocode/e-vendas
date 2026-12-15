package stores

import (
	"errors"
	"net/http"
	"strconv"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/stores"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
)

type pixQRResponse struct {
	BRCode      string `json:"br_code"`
	PixKeyType  string `json:"pix_key_type"`
	AmountCents *int64 `json:"amount_cents,omitempty"`
}

// GetStorePixQR devolve o BR Code estatico da chave Pix da loja
// (GET /stores/{store_id}/pix-qr?amount_cents=5000 opcional).
// So o dono gera: a chave embutida no QR e configuracao de pagamento
// da loja, igual ao update que cadastra a chave.
func (h *storeHandler) GetStorePixQR(w http.ResponseWriter, r *http.Request) {

	storeID, ok := middleware.StoreIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	role, _ := middleware.StoreRoleFromContext(r.Context())
	if role != stores.StoreRoleOwner {
		responses.ResponseError(w, http.StatusForbidden, "forbidden", "apenas o dono pode gerar o QR Pix da loja")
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

	result, err := h.storeCase.StorePixQR(r.Context(), userID, storeID, amountCents)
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

		shared.LogErroInterno(r.Context(), "stores.pixqr", err, 0)
		responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
		return
	}

	responses.JSON(w, http.StatusOK, pixQRResponse{
		BRCode:      result.BRCode,
		PixKeyType:  result.PixKeyType,
		AmountCents: result.AmountCents,
	})
}
