package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/config"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/db"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
)

const batchSize = 100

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
	outboxRepo := db.NewOutboxRepository(gormDB)

	amqpConn, err := messaging.Dial(cfg.AMQPURL)
	if err != nil {
		slog.Error("amqp dial failed", "error", err)
		os.Exit(1)
	}
	defer amqpConn.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	interval := time.Duration(cfg.DispatchIntervalMS) * time.Millisecond
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	slog.Info("outbox dispatcher started", "interval_ms", cfg.DispatchIntervalMS)
	for {
		select {
		case <-ctx.Done():
			slog.Info("shutting down outbox dispatcher")
			return
		case <-ticker.C:
			dispatchOnce(ctx, outboxRepo, amqpConn)
		}
	}
}

func dispatchOnce(ctx context.Context, outboxRepo *db.OutboxRepository, amqpConn *messaging.Conn) {
	rows, err := outboxRepo.FetchUnpublished(ctx, batchSize)
	if err != nil {
		slog.Error("fetch unpublished failed", "error", err)
		return
	}
	if len(rows) == 0 {
		return
	}
	published := make([]int64, 0, len(rows))
	for _, row := range rows {
		if err := amqpConn.Publish(ctx, row.Event); err != nil {
			slog.Error("publish failed", "event", row.Event.EventName, "error", err)
			continue
		}
		published = append(published, row.ID)
	}
	if err := outboxRepo.MarkPublished(ctx, published); err != nil {
		slog.Error("mark published failed", "error", err)
	}
}
