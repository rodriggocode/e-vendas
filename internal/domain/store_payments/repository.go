package store_payments

import (
	"context"
	"time"
)

type Repository interface {
	// CreateStorePayment lanca um recebimento da plataforma; grava o
	// nome atual da loja como snapshot no registro.
	CreateStorePayment(ctx context.Context, registeredBy int, payment *StorePayment) error
	// ListStorePayments lista recebimentos (mais recentes primeiro);
	// storeID vazio lista de todas as lojas; month (AAAA-MM) vazio
	// lista todo o historico.
	ListStorePayments(ctx context.Context, storeID, month string) ([]StorePayment, error)
	// DeleteStorePayment estorna um lancamento (admin lancou errado).
	DeleteStorePayment(ctx context.Context, paymentID string) error
	// SetMonthlyFee define a mensalidade acordada da loja.
	SetMonthlyFee(ctx context.Context, storeID string, monthlyFeeCents int64) error
	// GetFinanceOverview monta o painel do mes: lojas com
	// mensalidade, recebido, saldo e os totais do mes.
	GetFinanceOverview(ctx context.Context, monthStart, monthEnd time.Time) (*FinanceOverview, error)
	// SetPaymentDueDay define o dia de vencimento da mensalidade.
	SetPaymentDueDay(ctx context.Context, storeID string, dueDay int) error
	// ListReminderCandidates lista lojas ativas com mensalidade e
	// dono contactavel, ja com o total recebido no ciclo [start,end).
	ListReminderCandidates(ctx context.Context, cycleStart, cycleEnd time.Time) ([]ReminderCandidate, error)
	// ClaimBillingReminder registra a intencao do envio; false quando
	// o lembrete daquele tipo ja saiu neste ciclo (nao repetir).
	ClaimBillingReminder(ctx context.Context, storeID, kind, cycleMonth, channel, recipient string) (bool, error)
	// ReleaseBillingReminder desfaz o Claim quando o envio falha
	// (o proximo ciclo do worker tenta de novo).
	ReleaseBillingReminder(ctx context.Context, storeID, kind, cycleMonth, channel string) error
	// AutoPauseStore pausa a loja marcando a origem no sistema
	// (falta de pagamento); so ela tem reabertura automatica ao quitar.
	AutoPauseStore(ctx context.Context, storeID string) error
	// StoreBillingState devolve mensalidade, total recebido no ciclo
	// [start,end) e se a pausa atual foi do sistema.
	StoreBillingState(ctx context.Context, storeID string, cycleStart, cycleEnd time.Time) (monthlyFeeCents, paidInCycleCents int64, pausedBySystem bool, err error)
	// ClearSystemPause reabre a loja SOMENTE se a pausa foi do sistema
	// (pausa manual do dono/admin nunca e tocada pela automacao).
	ClearSystemPause(ctx context.Context, storeID string) error
}
