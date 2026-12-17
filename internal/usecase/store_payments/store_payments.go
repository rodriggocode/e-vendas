package store_payments

import (
	"context"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_payments"
)

// O painel financeiro e do mes de America/Fortaleza (a plataforma so
// atende o Maranhao): o corte mes usa o fuso local, nao UTC.
var fortaleza = time.FixedZone("America/Fortaleza", -3*60*60)

type StorePaymentUseCase struct {
	repo store_payments.Repository
}

func NewStorePaymentUseCase(repo store_payments.Repository) *StorePaymentUseCase {
	return &StorePaymentUseCase{repo: repo}
}

type CreateInput struct {
	AmountCents int64
	Method      string
	PaidAt      *time.Time
	Notes       string
}

// A plataforma recebe dos lojistas por Pix, debito, dinheiro ou
// credito (decisao do Rodrigo, 2026-12-15) — espelha o CHECK da
// migration 000031.
var metodosAceitos = map[string]bool{
	"pix":        true,
	"debit":      true,
	"cash":       true,
	"credit":     true,
	"asaac":      true,
	"installment": true,
}

// CreateStorePayment lanca um recebimento do lojista para a
// plataforma (so admin, conferido no handler com RequireAdmin).
func (uc *StorePaymentUseCase) CreateStorePayment(ctx context.Context, adminID int, storeID string, in CreateInput) (*store_payments.StorePayment, error) {
	if in.AmountCents <= 0 {
		return nil, &domain.ValidationError{Message: "informe um valor maior que zero"}
	}
	method := strings.ToLower(strings.TrimSpace(in.Method))
	if method == "" {
		method = "pix"
	}
	if !metodosAceitos[method] {
		return nil, &domain.ValidationError{Message: "metodo invalido: use pix, debit, cash ou credit"}
	}
	notes := strings.TrimSpace(in.Notes)
	if utf8.RuneCountInString(notes) > 1000 {
		return nil, &domain.ValidationError{Message: "observacao deve ter no maximo 1000 caracteres"}
	}
	paidAt := time.Now()
	if in.PaidAt != nil {
		paidAt = *in.PaidAt
	}

	payment := &store_payments.StorePayment{
		StoreID:     &storeID,
		AmountCents: in.AmountCents,
		Method:      method,
		PaidAt:      paidAt,
		Notes:       notes,
	}
	if err := uc.repo.CreateStorePayment(ctx, adminID, payment); err != nil {
		return nil, err
	}

	slog.InfoContext(ctx, "auditoria: recebimento de lojista lancado",
		"op", "store_payments.create", "user_id", adminID, "store_id", storeID,
		"amount_cents", in.AmountCents, "method", method)

	// Se for asaac, sincroniza cliente e cobrança no Asaac
	if method == "asaac" {
		uc.sincronizarAsaac(ctx, storeID, in.AmountCents, notes)
	}

	uc.reabrirSeQuitouPeloSistema(ctx, adminID, storeID, paidAt)
	return payment, nil
}

// reabrirSeQuitouPeloSistema reabre sozinha a loja que o sistema
// pausou por falta de pagamento assim que este recebimento quita o
// ciclo. Pausa manual (dono/admin) nunca e tocada: a marca
// paused_by_system so existe na pausa automatica. Falha aqui nao
// derruba o lancamento (ja gravado) — fica no log para conferencia.
func (uc *StorePaymentUseCase) reabrirSeQuitouPeloSistema(ctx context.Context, adminID int, storeID string, paidAt time.Time) {
	local := paidAt.In(fortaleza)
	inicio := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, fortaleza)
	fim := inicio.AddDate(0, 1, 0)

	fee, paid, bySystem, err := uc.repo.StoreBillingState(ctx, storeID, inicio, fim)
	if err != nil {
		slog.ErrorContext(ctx, "reabertura automatica: consulta falhou",
			"op", "store_payments.reopen_check", "user_id", adminID, "store_id", storeID)
		return
	}
	if !bySystem || fee <= 0 || paid < fee {
		return
	}
	if err := uc.repo.ClearSystemPause(ctx, storeID); err != nil {
		slog.ErrorContext(ctx, "reabertura automatica: falhou",
			"op", "store_payments.reopen_check", "user_id", adminID, "store_id", storeID)
		return
	}
	slog.InfoContext(ctx, "auditoria: loja reaberta automaticamente ao quitar o ciclo",
		"op", "store_payments.reopen", "user_id", adminID, "store_id", storeID)
}

// ListStorePayments lista recebimentos com filtros opcionais.
func (uc *StorePaymentUseCase) ListStorePayments(ctx context.Context, storeID, month string) ([]store_payments.StorePayment, error) {
	month = strings.TrimSpace(month)
	if month != "" {
		if _, err := parseMonth(month); err != nil {
			return nil, err
		}
	}
	return uc.repo.ListStorePayments(ctx, strings.TrimSpace(storeID), month)
}

// DeleteStorePayment estorna um lancamento errado do admin.
func (uc *StorePaymentUseCase) DeleteStorePayment(ctx context.Context, adminID int, paymentID string) error {
	if err := uc.repo.DeleteStorePayment(ctx, paymentID); err != nil {
		return err
	}
	slog.InfoContext(ctx, "auditoria: recebimento de lojista estornado",
		"op", "store_payments.delete", "user_id", adminID, "payment_id", paymentID)
	return nil
}

// SetMonthlyFee define a mensalidade acordada da loja (0 = sem acordo).
func (uc *StorePaymentUseCase) SetMonthlyFee(ctx context.Context, adminID int, storeID string, monthlyFeeCents int64) error {
	if monthlyFeeCents < 0 {
		return &domain.ValidationError{Message: "mensalidade nao pode ser negativa"}
	}
	if err := uc.repo.SetMonthlyFee(ctx, storeID, monthlyFeeCents); err != nil {
		return err
	}
	slog.InfoContext(ctx, "auditoria: mensalidade da loja definida",
		"op", "store_payments.set_fee", "user_id", adminID, "store_id", storeID, "monthly_fee_cents", monthlyFeeCents)
	return nil
}

// GetFinanceOverview monta o painel do mes (vazio = mes atual).
func (uc *StorePaymentUseCase) GetFinanceOverview(ctx context.Context, month string) (*store_payments.FinanceOverview, error) {
	month = strings.TrimSpace(month)
	if month == "" {
		month = time.Now().In(fortaleza).Format("2006-01")
	}
	start, err := parseMonth(month)
	if err != nil {
		return nil, err
	}
	return uc.repo.GetFinanceOverview(ctx, start, start.AddDate(0, 1, 0))
}

// parseMonth converte "AAAA-MM" no inicio do mes em America/Fortaleza.
func parseMonth(month string) (time.Time, error) {
	t, err := time.ParseInLocation("2006-01", month, fortaleza)
	if err != nil || t.Format("2006-01") != month {
		return time.Time{}, &domain.ValidationError{Message: "mes invalido: use o formato AAAA-MM"}
	}
	return t, nil
}

// sincronizarAsaac integra o recebimento com a API do Asaac.
// Cria cliente e gera cobranca/PIX na conta do lojista (sandbox ou producao).
func (uc *StorePaymentUseCase) sincronizarAsaac(ctx context.Context, storeID string, amountCents int64, notes string) {
	// TODO: Implementar comunicacao real com Asaac API
	// - Buscar cliente por email/loja
	// - Criar cliente se nao existir
	// - Gerar cobranca do tipo PIX ou boleto
	// - Atualizar status no sistema

	slog.WarnContext(ctx, "integracao: sincronizacao Asaac chamada (placeholder)",
		"store_id", storeID, "amount_cents", amountCents, "notes", notes)
}
