package store_payments

import (
	"context"
	"log/slog"
	"time"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_payments"
)

// BillingReminderMailer e o minimo de envio que os lembretes
// precisam (o provedor concreto e o mailer.ResendMailer).
type BillingReminderMailer interface {
	SendBillingReminder(ctx context.Context, to, storeName, kind string, dueDate time.Time, amountCents, paidCents int64) error
}

const billingReminderChannel = "email"

// Dias antes do vencimento em que o lembrete "vai vencer" sai.
const diasAvisoVencimento = 5

// Dias DEPOIS do vencimento em que a pausa automatica acontece
// (so depois que vence — decisao do Rodrigo, 2026-12-16). Ex.:
// vence dia 05, aviso de vencido dia 06, pausa automatica dia 08
// se o ciclo continuar sem quitar.
const diasParaPausaAutomatica = 3

// SetPaymentDueDay define o dia de vencimento da mensalidade.
func (uc *StorePaymentUseCase) SetPaymentDueDay(ctx context.Context, adminID int, storeID string, dueDay int) error {
	if dueDay < 1 || dueDay > 28 {
		return &domain.ValidationError{Message: "dia de vencimento deve ser entre 1 e 28"}
	}
	if err := uc.repo.SetPaymentDueDay(ctx, storeID, dueDay); err != nil {
		return err
	}
	slog.InfoContext(ctx, "auditoria: dia de vencimento definido",
		"op", "store_payments.set_due_day", "user_id", adminID, "store_id", storeID, "due_day", dueDay)
	return nil
}

// RunBillingReminders executa uma rodada de lembretes de cobranca
// (chamada de hora em hora pelo worker):
//
//   - ate 5 dias antes do vencimento: avisa que vai vencer;
//   - depois do vencimento, sem pagar o mes: avisa que venceu e que
//     a loja fica suspensa ate regularizar;
//   - vencimento + 3 dias sem quitar: pausa AUTOMATICA da loja
//     (so depois que vence), marcada paused_by_system — ao quitar o
//     ciclo ela reabre sozinha; suspender/excluir continuam manuais
//     do admin, e pausa manual do dono nunca e tocada aqui.
//
// A trava de um aviso por tipo/ciclo mora no banco
// (billing_notifications), entao rodar toda hora nao repete nada.
// Retorna quantos lembretes foram enviados nesta rodada.
func (uc *StorePaymentUseCase) RunBillingReminders(ctx context.Context, mailer BillingReminderMailer) (int, error) {
	agora := time.Now().In(fortaleza)
	hoje := time.Date(agora.Year(), agora.Month(), agora.Day(), 0, 0, 0, 0, fortaleza)
	cicloInicio := time.Date(agora.Year(), agora.Month(), 1, 0, 0, 0, 0, fortaleza)
	cicloFim := cicloInicio.AddDate(0, 1, 0)
	ciclo := cicloInicio.Format("2006-01")

	candidatas, err := uc.repo.ListReminderCandidates(ctx, cicloInicio, cicloFim)
	if err != nil {
		return 0, err
	}

	enviados := 0
	for _, c := range candidatas {
		if c.PaidInCycleCents >= c.MonthlyFeeCents {
			continue // em dia no ciclo: nada a lembrar
		}
		vencimento := time.Date(agora.Year(), agora.Month(), c.PaymentDueDay, 0, 0, 0, 0, fortaleza)

		// E-mail: aviso antes de vencer ou aviso de vencido.
		var kind string
		switch {
		case hoje.After(vencimento):
			kind = store_payments.ReminderOverdue
		case !hoje.Before(vencimento.AddDate(0, 0, -diasAvisoVencimento)) && hoje.Before(vencimento):
			kind = store_payments.ReminderDueSoon
		}

		if kind != "" {
			claim, err := uc.repo.ClaimBillingReminder(ctx, c.StoreID, kind, ciclo, billingReminderChannel, c.OwnerEmail)
			if err != nil {
				slog.ErrorContext(ctx, "lembrete de cobranca: claim falhou",
					"op", "store_payments.reminders", "store_id", c.StoreID, "kind", kind)
			} else if claim {
				if err := mailer.SendBillingReminder(ctx, c.OwnerEmail, c.StoreName, kind, vencimento, c.MonthlyFeeCents, c.PaidInCycleCents); err != nil {
					slog.WarnContext(ctx, "lembrete de cobranca: envio falhou, liberando para nova tentativa",
						"op", "store_payments.reminders", "store_id", c.StoreID, "kind", kind)
					if rerr := uc.repo.ReleaseBillingReminder(ctx, c.StoreID, kind, ciclo, billingReminderChannel); rerr != nil {
						slog.ErrorContext(ctx, "lembrete de cobranca: release falhou",
							"op", "store_payments.reminders.release", "store_id", c.StoreID)
					}
				} else {
					enviados++
					slog.InfoContext(ctx, "auditoria: lembrete de cobranca enviado",
						"op", "store_payments.reminders.send", "store_id", c.StoreID, "kind", kind, "cycle", ciclo)
				}
			}
			// claim=false: ja avisado neste ciclo — a pausa abaixo roda igual.
		}

		// Pausa automatica: SOMENTE depois do vencimento (decisao do
		// Rodrigo, 2026-12-16) — vencimento + diasParaPausaAutomatica
		// sem quitar o ciclo, a loja pausa sozinha (marcada como do
		// sistema). Pausa manual do dono nunca e tocada aqui.
		if !c.Paused && !hoje.Before(vencimento.AddDate(0, 0, diasParaPausaAutomatica)) {
			if err := uc.repo.AutoPauseStore(ctx, c.StoreID); err != nil {
				slog.ErrorContext(ctx, "pausa automatica: falhou",
					"op", "store_payments.auto_pause", "store_id", c.StoreID)
				continue
			}
			slog.InfoContext(ctx, "auditoria: loja pausada automaticamente por falta de pagamento",
				"op", "store_payments.auto_pause", "store_id", c.StoreID, "cycle", ciclo)
		}
	}
	return enviados, nil
}

