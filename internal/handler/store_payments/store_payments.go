package store_payments

import (
	"errors"
	"net/http"
	"time"

	"e-vendas/internal/domain"
	"e-vendas/internal/handler/shared"
	"e-vendas/internal/middleware"
	"e-vendas/internal/responses"
	storepaymentusecase "e-vendas/internal/usecase/store_payments"
)

type storePaymentHandler struct {
	paymentCase *storepaymentusecase.StorePaymentUseCase
}

func NewStorePaymentHandler(paymentCase *storepaymentusecase.StorePaymentUseCase) storePaymentHandler {
	return storePaymentHandler{paymentCase: paymentCase}
}

type createStorePaymentRequest struct {
	AmountCents int64      `json:"amount_cents"`
	Method      string     `json:"method"`
	PaidAt      *time.Time `json:"paid_at"`
	Notes       string     `json:"notes"`
}

type setMonthlyFeeRequest struct {
	MonthlyFeeCents int64 `json:"monthly_fee_cents"`
}

type setPaymentDueDayRequest struct {
	PaymentDueDay int `json:"payment_due_day"`
}

func responderErro(w http.ResponseWriter, r *http.Request, op string, userID int, err error) {
	var vErr *domain.ValidationError
	if errors.As(err, &vErr) {
		responses.ResponseError(w, http.StatusUnprocessableEntity, "validation_error", vErr.Message)
		return
	}
	if errors.Is(err, domain.ErrNotFound) {
		responses.ResponseError(w, http.StatusNotFound, "not_found", "loja ou lancamento nao encontrado")
		return
	}
	shared.LogErroInterno(r.Context(), op, err, userID)
	responses.ResponseError(w, http.StatusInternalServerError, "internal_error", "erro interno")
}

// CreateStorePayment lanca um recebimento do lojista
// (POST /admin/stores/{store_id}/payments): so admin da plataforma.
func (h *storePaymentHandler) CreateStorePayment(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	var req createStorePaymentRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	payment, err := h.paymentCase.CreateStorePayment(r.Context(), adminID, r.PathValue("store_id"), storepaymentusecase.CreateInput{
		AmountCents: req.AmountCents,
		Method:      req.Method,
		PaidAt:      req.PaidAt,
		Notes:       req.Notes,
	})
	if err != nil {
		responderErro(w, r, "store_payments.create", adminID, err)
		return
	}
	responses.JSON(w, http.StatusCreated, payment)
}

// ListStorePayments lista recebimentos
// (GET /admin/finance/payments?store_id=&month=AAAA-MM): so admin.
func (h *storePaymentHandler) ListStorePayments(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	out, err := h.paymentCase.ListStorePayments(r.Context(), r.URL.Query().Get("store_id"), r.URL.Query().Get("month"))
	if err != nil {
		responderErro(w, r, "store_payments.list", adminID, err)
		return
	}
	responses.JSON(w, http.StatusOK, out)
}

// DeleteStorePayment estorna um lancamento
// (DELETE /admin/finance/payments/{id}): so admin.
func (h *storePaymentHandler) DeleteStorePayment(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	if err := h.paymentCase.DeleteStorePayment(r.Context(), adminID, r.PathValue("id")); err != nil {
		responderErro(w, r, "store_payments.delete", adminID, err)
		return
	}
	responses.JSON(w, http.StatusNoContent, nil)
}

// SetMonthlyFee define a mensalidade da loja
// (PUT /admin/stores/{store_id}/monthly-fee): so admin.
func (h *storePaymentHandler) SetMonthlyFee(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	var req setMonthlyFeeRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.paymentCase.SetMonthlyFee(r.Context(), adminID, r.PathValue("store_id"), req.MonthlyFeeCents); err != nil {
		responderErro(w, r, "store_payments.set_fee", adminID, err)
		return
	}
	responses.JSON(w, http.StatusOK, struct {
		StoreID         string `json:"store_id"`
		MonthlyFeeCents int64  `json:"monthly_fee_cents"`
	}{StoreID: r.PathValue("store_id"), MonthlyFeeCents: req.MonthlyFeeCents})
}

// SetPaymentDueDay define o dia de vencimento da mensalidade
// (PUT /admin/stores/{store_id}/payment-due-day): so admin.
func (h *storePaymentHandler) SetPaymentDueDay(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	var req setPaymentDueDayRequest
	if !shared.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.paymentCase.SetPaymentDueDay(r.Context(), adminID, r.PathValue("store_id"), req.PaymentDueDay); err != nil {
		responderErro(w, r, "store_payments.set_due_day", adminID, err)
		return
	}
	responses.JSON(w, http.StatusOK, struct {
		StoreID       string `json:"store_id"`
		PaymentDueDay int    `json:"payment_due_day"`
	}{StoreID: r.PathValue("store_id"), PaymentDueDay: req.PaymentDueDay})
}

// GetFinanceOverview e o painel do mes
// (GET /admin/finance/overview?month=AAAA-MM): so admin.
func (h *storePaymentHandler) GetFinanceOverview(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		responses.ResponseError(w, http.StatusUnauthorized, "unauthorized", "token invalido ou ausente")
		return
	}

	out, err := h.paymentCase.GetFinanceOverview(r.Context(), r.URL.Query().Get("month"))
	if err != nil {
		responderErro(w, r, "store_payments.overview", adminID, err)
		return
	}
	responses.JSON(w, http.StatusOK, out)
}
