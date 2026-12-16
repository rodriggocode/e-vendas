package store_payments

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"e-vendas/internal/domain"
	"e-vendas/internal/domain/store_payments"
	"e-vendas/internal/repository/postgres"
)

// SetPaymentDueDay define o dia de vencimento da mensalidade.
func (repo *StorePaymentRepository) SetPaymentDueDay(ctx context.Context, storeID string, dueDay int) error {
	tag, err := repo.db.Exec(ctx,
		`UPDATE stores SET payment_due_day = $2 WHERE id = $1::uuid`, storeID, dueDay)
	if err != nil {
		return mapStorePaymentErr(ctx, "store_payments.set_due_day", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ListReminderCandidates lista as lojas ATIVAS com mensalidade
// definida e e-mail do dono, ja com o total recebido no ciclo
// [cycleStart, cycleEnd). Loja pausada entra tambem: o lembrete de
// vencido e justamente para quem nao pagou (a suspensao e manual).
func (repo *StorePaymentRepository) ListReminderCandidates(ctx context.Context, cycleStart, cycleEnd time.Time) ([]store_payments.ReminderCandidate, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT s.id, s.name, u.email, s.monthly_fee_cents, s.payment_due_day, s.paused, s.paused_by_system,
			COALESCE(SUM(p.amount_cents), 0) AS paid_in_cycle
		FROM stores s
		JOIN store_users su ON su.store_id = s.id AND su.role = 'owner'
		JOIN users u ON u.id = su.user_id AND u.active
		LEFT JOIN store_payments p
			ON p.store_id = s.id AND p.paid_at >= $1 AND p.paid_at < $2
		WHERE s.status = 'active' AND s.monthly_fee_cents > 0
		GROUP BY s.id, u.email
		ORDER BY s.name`, cycleStart, cycleEnd)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.reminders.candidates", err)
	}
	defer rows.Close()

	out := make([]store_payments.ReminderCandidate, 0)
	for rows.Next() {
		var c store_payments.ReminderCandidate
		if err := rows.Scan(&c.StoreID, &c.StoreName, &c.OwnerEmail,
			&c.MonthlyFeeCents, &c.PaymentDueDay, &c.Paused, &c.PausedBySystem, &c.PaidInCycleCents); err != nil {
			return nil, postgres.ErroDB(ctx, "store_payments.reminders.candidates.scan", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.reminders.candidates.rows", err)
	}
	return out, nil
}

// ClaimBillingReminder registra o envio antes de mandar: a UNIQUE
// (loja, tipo, ciclo, canal) garante um lembrete por ciclo mesmo com
// o worker rodando de hora em hora. False = ja avisado neste ciclo.
func (repo *StorePaymentRepository) ClaimBillingReminder(ctx context.Context, storeID, kind, cycleMonth, channel, recipient string) (bool, error) {
	var id string
	err := repo.db.QueryRow(ctx, `
		INSERT INTO billing_notifications (store_id, kind, cycle_month, channel, recipient)
		VALUES ($1::uuid, $2, $3, $4, $5)
		ON CONFLICT (store_id, kind, cycle_month, channel) DO NOTHING
		RETURNING id`, storeID, kind, cycleMonth, channel, recipient).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		// Sem linha retornada: conflito = lembrete ja enviado no ciclo.
		return false, nil
	}
	if err != nil {
		return false, postgres.ErroDB(ctx, "store_payments.reminders.claim", err)
	}
	return true, nil
}

// AutoPauseStore pausa a loja marcando a pausa como do sistema
// (falta de pagamento). So pausa marcada assim tem reabertura
// automatica quando o ciclo for quitado.
func (repo *StorePaymentRepository) AutoPauseStore(ctx context.Context, storeID string) error {
	_, err := repo.db.Exec(ctx, `
		UPDATE stores SET paused = TRUE, paused_by_system = TRUE
		WHERE id = $1::uuid`, storeID)
	if err != nil {
		return mapStorePaymentErr(ctx, "store_payments.auto_pause", err)
	}
	return nil
}

// StoreBillingState devolve mensalidade, total recebido no ciclo
// [start,end) e se a pausa atual foi do sistema.
func (repo *StorePaymentRepository) StoreBillingState(ctx context.Context, storeID string, cycleStart, cycleEnd time.Time) (int64, int64, bool, error) {
	var fee, paid int64
	var bySystem bool
	err := repo.db.QueryRow(ctx, `
		SELECT s.monthly_fee_cents, s.paused_by_system,
			COALESCE(SUM(p.amount_cents), 0)
		FROM stores s
		LEFT JOIN store_payments p
			ON p.store_id = s.id AND p.paid_at >= $2 AND p.paid_at < $3
		WHERE s.id = $1::uuid
		GROUP BY s.id`, storeID, cycleStart, cycleEnd).Scan(&fee, &bySystem, &paid)
	if err != nil {
		return 0, 0, false, mapStorePaymentErr(ctx, "store_payments.billing_state", err)
	}
	return fee, paid, bySystem, nil
}

// ClearSystemPause reabre a loja SOMENTE se a pausa foi do sistema.
func (repo *StorePaymentRepository) ClearSystemPause(ctx context.Context, storeID string) error {
	_, err := repo.db.Exec(ctx, `
		UPDATE stores SET paused = FALSE, paused_by_system = FALSE
		WHERE id = $1::uuid AND paused_by_system`, storeID)
	if err != nil {
		return mapStorePaymentErr(ctx, "store_payments.clear_system_pause", err)
	}
	return nil
}

// ReleaseBillingReminder desfaz o Claim quando o envio falha.
func (repo *StorePaymentRepository) ReleaseBillingReminder(ctx context.Context, storeID, kind, cycleMonth, channel string) error {
	_, err := repo.db.Exec(ctx, `
		DELETE FROM billing_notifications
		WHERE store_id = $1::uuid AND kind = $2 AND cycle_month = $3 AND channel = $4`,
		storeID, kind, cycleMonth, channel)
	if err != nil {
		return postgres.ErroDB(ctx, "store_payments.reminders.release", err)
	}
	return nil
}
