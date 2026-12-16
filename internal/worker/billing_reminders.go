package worker

import (
	"context"
	"log/slog"
	"time"

	storepaymentusecase "e-vendas/internal/usecase/store_payments"
)

// BillingReminderMailer e o minimo de envio para os lembretes de
// cobranca da plataforma (mesma convencao do OrderStatusMailer).
type BillingReminderMailer interface {
	SendBillingReminder(ctx context.Context, to, storeName, kind string, dueDate time.Time, amountCents, paidCents int64) error
}

// BillingReminderWorker roda a verificacao de vencimentos de hora em
// hora: lembra o lojista dias antes do prazo e avisa quando vence
// sem pagar. A trava de um aviso por ciclo mora no banco
// (billing_notifications), entao rodar sempre e seguro.
type BillingReminderWorker struct {
	uc     *storepaymentusecase.StorePaymentUseCase
	mailer BillingReminderMailer
}

func NewBillingReminderWorker(uc *storepaymentusecase.StorePaymentUseCase, mailer BillingReminderMailer) *BillingReminderWorker {
	return &BillingReminderWorker{uc: uc, mailer: mailer}
}

// Start roda uma rodada imediata e depois de hora em hora, ate o
// contexto cancelar (shutdown do servidor).
func (w *BillingReminderWorker) Start(ctx context.Context) {
	w.RunOnce(ctx)
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.RunOnce(ctx)
		}
	}
}

// RunOnce executa uma rodada; falha de banco aqui so e logada (a
// proxima rodada tenta de novo).
func (w *BillingReminderWorker) RunOnce(ctx context.Context) {
	enviados, err := w.uc.RunBillingReminders(ctx, w.mailer)
	if err != nil {
		slog.ErrorContext(ctx, "worker de lembretes de cobranca: rodada falhou", "erro_tipo", tipoDe(err))
		return
	}
	if enviados > 0 {
		slog.InfoContext(ctx, "worker de lembretes de cobranca: lembretes enviados", "enviados", enviados)
	}
}
