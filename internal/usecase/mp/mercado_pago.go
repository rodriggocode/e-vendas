package mp

import (
	"bytes"
	"context"
	"e-vendas/internal/config"
	"e-vendas/internal/domain/stores"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

type MercadoPagoUsecase struct {
	repo       stores.Repository
	cfg        *config.Config
	httpClient *http.Client
}

func NewMercadoPagoUsecase(repo stores.Repository, cfg *config.Config) *MercadoPagoUsecase {
	return &MercadoPagoUsecase{
		repo:       repo,
		cfg:        cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// --- MÉTODO CORRIGIDO ---
// Permite obter a loja pelo ID no webhook (usa userID 0 para busca pura pelo ID)
func (u *MercadoPagoUsecase) GetStoreByID(ctx context.Context, storeID string) (*stores.Store, error) {
	// O repositório GetStoreByID exige userID.
	// Como o webhook vem do Mercado Pago, passarei 0 como userID e a loja será buscada
	// pelo ID exclusivamente. Se a loja não existir, o repositório retornará erro.
	// Ajuste o '0' conforme seu fluxo de usuários se necessário.
	return u.repo.GetStoreByID(ctx, 0, storeID)
}

type CreatePreferenceInput struct {
	StoreID         string
	Items           []map[string]interface{}
	BackURLs        map[string]string
	NotificationURL string
}

type CreatePreferenceOutput struct {
	InitPoint string
	Err       error
}

func (u *MercadoPagoUsecase) CreatePreference(ctx context.Context, in CreatePreferenceInput) *CreatePreferenceOutput {

	// Usa o novo método GetStoreByID
	store, err := u.GetStoreByID(ctx, in.StoreID)
	if err != nil {
		return &CreatePreferenceOutput{Err: fmt.Errorf("loja nao encontrada: %w", err)}
	}

	if store.MPAccessToken == "" {
		return &CreatePreferenceOutput{Err: fmt.Errorf("loja %s sem access_token MP", in.StoreID)}
	}

	body := map[string]interface{}{
		"items":            in.Items,
		"back_urls":        in.BackURLs,
		"notification_url": in.NotificationURL,
		"payment_methods": map[string]interface{}{
			"default_payment_method":  "pix",
			"allowed_payment_methods": []interface{}{"pix", "card"},
		},
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return &CreatePreferenceOutput{Err: fmt.Errorf("erro serializar: %w", err)}
	}

	req, err := http.NewRequest("POST", "https://api.mercadopago.com/checkout/preferences", bytes.NewReader(jsonBody))
	if err != nil {
		return &CreatePreferenceOutput{Err: fmt.Errorf("erro criar requisição: %w", err)}
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer"+store.MPAccessToken)

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return &CreatePreferenceOutput{Err: fmt.Errorf("erro chamar MP: %w", err)}
	}

	defer req.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &CreatePreferenceOutput{Err: fmt.Errorf("erro ler resposta: %w", err)}
	}

	if resp.StatusCode != http.StatusOK {
		return &CreatePreferenceOutput{Err: fmt.Errorf("MP status %d: %s", resp.StatusCode, string(respBody))}
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return &CreatePreferenceOutput{Err: fmt.Errorf("erro parsear: %w", err)}
	}

	initPoint, ok := result["init_point"].(string)
	if !ok {
		return &CreatePreferenceOutput{Err: fmt.Errorf("sem init_point")}
	}

	return &CreatePreferenceOutput{
		InitPoint: initPoint,
		Err:       nil,
	}
}
