package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/application/usecases"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/config"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/db"
	billinghttp "github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/http"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/mp"
	"github.com/gabrielAnFran/pos-billing-service/internal/presentation/handlers"
)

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
	idempotencyRepo := db.NewIdempotencyRepository(gormDB)

	mpClient := mp.NewHTTPClient(cfg.MPBaseURL, cfg.MPAccessToken)

	approveUC := usecases.NewApproveBudgetUseCase(budgetRepo)
	rejectUC := usecases.NewRejectBudgetUseCase(budgetRepo)
	webhookUC := usecases.NewHandleMPWebhookUseCase(paymentRepo, budgetRepo, mpClient)

	h := billinghttp.Handlers{
		Budget:  handlers.NewBudgetHandler(budgetRepo, approveUC, rejectUC),
		Payment: handlers.NewPaymentHandler(paymentRepo),
		Webhook: handlers.NewWebhookHandler(webhookUC, cfg.MPWebhookSecret),
		Health:  handlers.NewHealthHandler(gormDB),
	}
	router := billinghttp.NewRouter(h, idempotencyRepo)

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		slog.Info("billing server listening", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	slog.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
}
