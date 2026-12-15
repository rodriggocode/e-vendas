package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"e-vendas/internal/domain/orders"
)

// OrderStatusMailer é o mínimo que o worker precisa do provedor de e-mail.
type OrderStatusMailer interface {
	SendOrderStatus(ctx context.Context, to, storeName string, orderNumber int64, trackingCode, status string) error
}

// NotificationWorker processa a fila order_notifications (outbox):
// o pedido grava o aviso na mesma transação e este worker envia depois,
// para sem travar — nem derrubar — o painel do lojista se o provedor cair.
// Canal whatsapp fica pendente até existir provedor configurado.
type NotificationWorker struct {
	repo   orders.Repository
	mailer OrderStatusMailer
	batch  int
}

func NewNotificationWorker(repo orders.Repository, mailer OrderStatusMailer) *NotificationWorker {
	return &NotificationWorker{repo: repo, mailer: mailer, batch: 20}
}

// Start roda o ciclo até o contexto cancelar (shutdown do servidor).
func (w *NotificationWorker) Start(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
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

// RunOnce envia um lote de e-mails pendentes. Falha de envio reagenda
// (backoff no repositório); falha de banco aqui só é logada.
func (w *NotificationWorker) RunOnce(ctx context.Context) {
	pending, err := w.repo.ClaimPendingEmailNotifications(ctx, w.batch)
	if err != nil {
		slog.ErrorContext(ctx, "worker de avisos: claim falhou", "erro_tipo", tipoDe(err))
		return
	}
	for _, p := range pending {
		err := w.mailer.SendOrderStatus(ctx, p.Destination, p.StoreName, p.OrderNumber, p.TrackingCode, p.ToStatus)
		if err != nil {
			slog.WarnContext(ctx, "worker de avisos: envio falhou, reagendando",
				"notification_id", p.NotificationID, "erro_tipo", tipoDe(err))
			if rerr := w.repo.MarkNotificationRetry(ctx, p.NotificationID, "falha no envio"); rerr != nil {
				slog.ErrorContext(ctx, "worker de avisos: retry falhou", "erro_tipo", tipoDe(rerr))
			}
			continue
		}
		if err := w.repo.MarkNotificationSent(ctx, p.NotificationID, ""); err != nil {
			slog.ErrorContext(ctx, "worker de avisos: marcar sent falhou", "erro_tipo", tipoDe(err))
		}
	}
}

func tipoDe(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%T", err)
}
