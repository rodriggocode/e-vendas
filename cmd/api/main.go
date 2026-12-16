package main

import (
	"context"
	"e-vendas/internal/config"
	"e-vendas/internal/mailer"
	"e-vendas/internal/repository/postgres"
	orderrepository "e-vendas/internal/repository/postgres/orders"
	storepaymentrepository "e-vendas/internal/repository/postgres/store_payments"
	"e-vendas/internal/router"
	storepaymentusecase "e-vendas/internal/usecase/store_payments"
	"e-vendas/internal/worker"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Logs estruturados em JSON (DEV-24): AccessLog, Recover e os erros
	// internos dos handlers saem como campos, não texto solto.
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	// Avisos de pedido ao cliente: a fila (outbox) é gravada na transação
	// do pedido; este worker só envia o e-mail depois, sem travar o painel.
	notifyWorker := worker.NewNotificationWorker(
		orderrepository.NewOrderRepository(db),
		mailer.NewResendMailer(cfg.ResendAPIKey, cfg.ResendFromEmail),
	)
	go notifyWorker.Start(ctx)

	// Lembretes de cobranca da plataforma (SaaS): avisa o lojista
	// dias antes do vencimento da mensalidade e quando vence sem
	// pagar. Canal atual: e-mail do dono (Resend); WhatsApp entra
	// quando houver provedor configurado.
	billingWorker := worker.NewBillingReminderWorker(
		storepaymentusecase.NewStorePaymentUseCase(storepaymentrepository.NewStorePaymentRepository(db)),
		mailer.NewResendMailer(cfg.ResendAPIKey, cfg.ResendFromEmail),
	)
	go billingWorker.Start(ctx)

	r := router.Router(db, cfg)

	srv := &http.Server{
		Handler:           r,
		Addr:              ":" + cfg.Port,
		WriteTimeout:      15 * time.Second,
		ReadTimeout:       5 * time.Second,
		IdleTimeout:       30 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}

	fmt.Printf("Server run: http://localhost:%s/\n", cfg.Port)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
		}
	}()

	sigCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	<-sigCtx.Done()
	log.Println("shutting down gracefully...")

	defer stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}

	log.Println("Server stopped")
}
