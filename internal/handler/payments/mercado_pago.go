package payments

import (
	"e-vendas/internal/config"
	"e-vendas/internal/responses"
	"e-vendas/internal/usecase/mp"
	"encoding/json"
	"fmt"
	"net/http"
)

type MercadoPagoHandler struct {
	cfg       *config.Config
	mpUseCase *mp.MercadoPagoUsecase
}

func NewMercadoPagoHandler(cfg *config.Config, mpUseCase *mp.MercadoPagoUsecase) *MercadoPagoHandler {
	return &MercadoPagoHandler{
		cfg:       cfg,
		mpUseCase: mpUseCase,
	}
}

func (h *MercadoPagoHandler) CreatePreferenceHandler(w http.ResponseWriter, r *http.Request) {

	var req struct {
		StoreID         string                   `json:"store_id"`
		Items           []map[string]interface{} `json:"items"`
		BackURLs        map[string]string        `json:"back_urls"`
		NotificationURL string                   `json:"notification_url"`
	}

	if err := json.NewDecoder(r.Body).Decode(req); err != nil {
		responses.ResponseError(
			w,
			http.StatusBadRequest,
			"invalid_json",
			err.Error(),
		)

		return
	}

	out := h.mpUseCase.CreatePreference(r.Context(), mp.CreatePreferenceInput{
		StoreID:         req.StoreID,
		Items:           req.Items,
		BackURLs:        req.BackURLs,
		NotificationURL: req.NotificationURL,
	})

	if out.Err != nil {
		responses.ResponseError(
			w,
			http.StatusInternalServerError,
			"mp_error",
			out.Err.Error(),
		)

		return
	}

	responses.JSON(w, http.StatusOK, map[string]string{
		"init_point": out.InitPoint,
	})

}

func (h *MercadoPagoHandler) WebhookHandler(w http.ResponseWriter, r *http.Request) {

	var notification map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&notification); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ntype, _ := notification["type"].(string)
	if ntype != "payment" {
		w.WriteHeader(http.StatusOK)
		return
	}

	externalRef := ""
	if data, ok := notification["data"].(map[string]interface{}); ok {
		if ref, ok := data["external_reference"].(string); ok {
			externalRef = ref
		}
	}

	if externalRef == "" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// CORREÇÃO AQUI: Usa GetStoreByID (que agora existe) em vez de GetByID
	_, err := h.mpUseCase.GetStoreByID(r.Context(), externalRef)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	status, _ := notification["data"].(map[string]interface{})["status"].(string)
	if status == "approved" || status == "paid" {
		fmt.Printf("Pagamento aprovado loja %s status %s\n", externalRef, status)
		// TODO: Atualizar status do pedido aqui
	}

	w.WriteHeader(http.StatusOK)
}
