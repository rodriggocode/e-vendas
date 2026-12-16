package store_payments

import "time"

// StorePayment e um recebimento da PLATAFORMA (lojista -> admin):
// a mensalidade que o dono da loja paga para ter a loja na
// plataforma. Nao confundir com payments de pedido (cliente -> loja).
// StoreID vira NULL quando a loja e excluida pelo admin; StoreName
// guarda o nome da epoca para o historico financeiro sobreviver.
type StorePayment struct {
	ID           string    `json:"id"`
	StoreID      *string   `json:"store_id"`
	StoreName    string    `json:"store_name"`
	AmountCents  int64     `json:"amount_cents"`
	Method       string    `json:"method"`
	PaidAt       time.Time `json:"paid_at"`
	Notes        string    `json:"notes"`
	RegisteredBy int       `json:"registered_by"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Situacoes financeiras da loja no mes (derivadas da mensalidade e
// do que foi recebido no mes).
const (
	SituationSemMensalidade = "sem_mensalidade" // monthly_fee_cents = 0
	SituationEmDia          = "em_dia"          // recebeu >= mensalidade
	SituationParcial        = "parcial"         // recebeu algo, abaixo da mensalidade
	SituationEmAberto       = "em_aberto"       // nada recebido no mes
)

// StoreFinanceRow e a linha da loja no painel financeiro do admin.
type StoreFinanceRow struct {
	StoreID         string `json:"store_id"`
	StoreName       string `json:"store_name"`
	Slug            string `json:"slug"`
	Status          string `json:"status"`
	Paused          bool   `json:"paused"`
	MonthlyFeeCents int64  `json:"monthly_fee_cents"`
	PaymentDueDay   int    `json:"payment_due_day"`
	PaidCents       int64  `json:"paid_cents"`
	BalanceCents    int64  `json:"balance_cents"`
	// PaidAllTimeCents e tudo que a loja ja pagou a plataforma
	// (todos os meses), para o balanco por loja.
	PaidAllTimeCents int64 `json:"paid_all_time_cents"`
	// PausedBySystem marca a pausa automatica por falta de pagamento
	// (a tela mostra o motivo; pausa manual nao tem a marca).
	PausedBySystem bool   `json:"paused_by_system"`
	Situation      string `json:"situation"`
}

// ReceivedByMethod quebra o que entrou no mes por forma de
// recebimento (pix/debito/dinheiro/credito).
type ReceivedByMethod struct {
	Pix    int64 `json:"pix"`
	Debit  int64 `json:"debit"`
	Cash   int64 `json:"cash"`
	Credit int64 `json:"credit"`
}

// FinanceOverview e o resumo do mes para o painel do admin: total
// recebido no mes, acumulado historico, mes anterior (comparacao
// para o balanco) e a quebra por forma de pagamento.
type FinanceOverview struct {
	Month                      string            `json:"month"`
	TotalReceivedCents         int64             `json:"total_received_cents"`
	TotalReceivedAllTimeCents  int64             `json:"total_received_all_time_cents"`
	PreviousMonthReceivedCents int64             `json:"previous_month_received_cents"`
	PaymentsCount              int               `json:"payments_count"`
	ExpectedCents              int64             `json:"expected_cents"`
	ReceivedByMethod           ReceivedByMethod  `json:"received_by_method"`
	Stores                     []StoreFinanceRow `json:"stores"`
}

// Tipos de lembrete de cobranca (SaaS): antes do vencimento e apos
// o prazo. Um de cada por loja/mes/canal (trava no banco).
const (
	ReminderDueSoon = "due_soon" // dias antes de vencer
	ReminderOverdue = "overdue"  // prazo passou, pagamento em aberto
)

// ReminderCandidate e uma loja elegivel ao lembrete no ciclo atual:
// mensalidade definida, dona contactavel e quanto ja entrou no mes.
type ReminderCandidate struct {
	StoreID          string `json:"store_id"`
	StoreName        string `json:"store_name"`
	OwnerEmail       string `json:"owner_email"`
	MonthlyFeeCents  int64  `json:"monthly_fee_cents"`
	PaymentDueDay    int    `json:"payment_due_day"`
	PaidInCycleCents int64  `json:"paid_in_cycle_cents"`
	Paused           bool   `json:"paused"`
	PausedBySystem   bool   `json:"paused_by_system"`
}

// Situacao deriva o status financeiro da loja no mes a partir da
// mensalidade acordada e do total recebido no mes.
func Situacao(monthlyFeeCents, paidCents int64) string {
	switch {
	case monthlyFeeCents <= 0:
		return SituationSemMensalidade
	case paidCents >= monthlyFeeCents:
		return SituationEmDia
	case paidCents > 0:
		return SituationParcial
	default:
		return SituationEmAberto
	}
}
