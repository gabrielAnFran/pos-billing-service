package main

import (
	"context"
	"log/slog"
	"os"
	"syscall"

	"github.com/gabrielAnFran/pos-billing-service/internal/application/usecases"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/config"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/db"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/mp"

	"os/signal"
)

const serviceName = "billing-service"

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	cfg := config.Load()

	if err := db.Migrate(cfg.DBDSN, "migrations"); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}

	gormDB, err := db.Connect(cfg.DBDSN)
	if err != nil {
		slog.Error("db connect failed", "error", err)
		os.Exit(1)
	}

	budgetRepo := db.NewBudgetRepository(gormDB)
	paymentRepo := db.NewPaymentRepository(gormDB)
	processedRepo := db.NewProcessedEventRepository(gormDB)
	mpClient := mp.NewHTTPClient(cfg.MPBaseURL, cfg.MPAccessToken)

	generateBudgetUC := usecases.NewGenerateBudgetUseCase(budgetRepo, processedRepo)
	requestPaymentUC := usecases.NewRequestPaymentUseCase(paymentRepo, processedRepo, mpClient)
	refundPaymentUC := usecases.NewRefundPaymentUseCase(paymentRepo, processedRepo, mpClient)
	cancelBudgetUC := usecases.NewCancelBudgetUseCase(budgetRepo, processedRepo)

	amqpConn, err := messaging.Dial(cfg.AMQPURL)
	if err != nil {
		slog.Error("amqp dial failed", "error", err)
		os.Exit(1)
	}
	defer amqpConn.Close()

	if _, err := amqpConn.DeclareServiceQueue(serviceName, events.ConsumedRoutingKeys); err != nil {
		slog.Error("declare queue failed", "error", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	slog.Info("billing worker started")
	err = amqpConn.Consume(ctx, serviceName, func(ctx context.Context, ev messaging.Event) error {
		switch ev.EventName {
		case events.GenerateBudgetCommand:
			return generateBudgetUC.Handle(ctx, ev)
		case events.RequestPaymentCommand:
			return requestPaymentUC.Handle(ctx, ev)
		case events.RefundPaymentCommand:
			return refundPaymentUC.Handle(ctx, ev)
		case events.CancelBudgetCommand:
			return cancelBudgetUC.Handle(ctx, ev)
		default:
			slog.Warn("unknown event, ignoring", "event", ev.EventName)
			return nil
		}
	})
	if err != nil && ctx.Err() == nil {
		slog.Error("consumer stopped unexpectedly", "error", err)
		os.Exit(1)
	}
	slog.Info("shutting down worker")
}
