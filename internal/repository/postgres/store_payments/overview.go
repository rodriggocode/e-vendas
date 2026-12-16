package store_payments

import (
	"context"
	"time"

	"e-vendas/internal/domain/store_payments"
	"e-vendas/internal/repository/postgres"
)

// GetFinanceOverview monta o painel do mes: uma linha por loja (com
// mensalidade acordada, quanto entrou no mes e o saldo) mais os
// totais. Lojas excluidas nao aparecem (sumiram de stores); os
// recebimentos delas continuam contando no total via store_payments.
func (repo *StorePaymentRepository) GetFinanceOverview(ctx context.Context, monthStart, monthEnd time.Time) (*store_payments.FinanceOverview, error) {
	rows, err := repo.db.Query(ctx, `
		SELECT s.id, s.name, s.slug, s.status, s.paused, s.paused_by_system, s.monthly_fee_cents, s.payment_due_day,
			COALESCE(SUM(p.amount_cents) FILTER (WHERE p.paid_at >= $1 AND p.paid_at < $2), 0) AS paid,
			COALESCE(SUM(p.amount_cents), 0) AS paid_all_time
		FROM stores s
		LEFT JOIN store_payments p ON p.store_id = s.id
		GROUP BY s.id
		ORDER BY s.name`, monthStart, monthEnd)
	if err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.overview", err)
	}
	defer rows.Close()

	out := &store_payments.FinanceOverview{
		Month:  monthStart.Format("2006-01"),
		Stores: make([]store_payments.StoreFinanceRow, 0),
	}
	for rows.Next() {
		var r store_payments.StoreFinanceRow
		if err := rows.Scan(&r.StoreID, &r.StoreName, &r.Slug, &r.Status, &r.Paused, &r.PausedBySystem,
			&r.MonthlyFeeCents, &r.PaymentDueDay, &r.PaidCents, &r.PaidAllTimeCents); err != nil {
			return nil, postgres.ErroDB(ctx, "store_payments.overview.scan", err)
		}
		r.BalanceCents = r.MonthlyFeeCents - r.PaidCents
		r.Situation = store_payments.Situacao(r.MonthlyFeeCents, r.PaidCents)
		out.Stores = append(out.Stores, r)
		out.ExpectedCents += r.MonthlyFeeCents
		out.TotalReceivedCents += r.PaidCents
	}
	if err := rows.Err(); err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.overview.rows", err)
	}

	// O total recebido inclui pagamentos de lojas ja excluidas (o
	// dinheiro entrou igual); por isso ele vem de store_payments e
	// nao da soma das linhas acima.
	var total int64
	var count int
	if err := repo.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount_cents), 0), COUNT(*)
		FROM store_payments WHERE paid_at >= $1 AND paid_at < $2`, monthStart, monthEnd).
		Scan(&total, &count); err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.overview.total", err)
	}
	out.TotalReceivedCents = total
	out.PaymentsCount = count

	// Balanco: acumulado historico, mes anterior e a quebra por
	// forma de recebimento do mes corrente.
	var allTime int64
	if err := repo.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount_cents), 0) FROM store_payments`).Scan(&allTime); err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.overview.all_time", err)
	}
	out.TotalReceivedAllTimeCents = allTime

	prevStart := monthStart.AddDate(0, -1, 0)
	var prevTotal int64
	if err := repo.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(amount_cents), 0) FROM store_payments
		WHERE paid_at >= $1 AND paid_at < $2`, prevStart, monthStart).Scan(&prevTotal); err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.overview.previous_month", err)
	}
	out.PreviousMonthReceivedCents = prevTotal

	if err := repo.db.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(amount_cents) FILTER (WHERE method = 'pix'), 0),
			COALESCE(SUM(amount_cents) FILTER (WHERE method = 'debit'), 0),
			COALESCE(SUM(amount_cents) FILTER (WHERE method = 'cash'), 0),
			COALESCE(SUM(amount_cents) FILTER (WHERE method = 'credit'), 0)
		FROM store_payments WHERE paid_at >= $1 AND paid_at < $2`,
		monthStart, monthEnd).Scan(&out.ReceivedByMethod.Pix, &out.ReceivedByMethod.Debit,
		&out.ReceivedByMethod.Cash, &out.ReceivedByMethod.Credit); err != nil {
		return nil, postgres.ErroDB(ctx, "store_payments.overview.by_method", err)
	}

	return out, nil
}
