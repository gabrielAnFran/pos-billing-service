//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	billingdb "github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/db"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

// TestRepositories exercises the GORM-backed repositories against a real
// Postgres instance: transactional Save (with and without an outbox event),
// FindByID/FindByPreferenceID hits and misses, idempotency key storage, and
// processed-event dedup bookkeeping.
func TestRepositories(t *testing.T) {
	ctx := context.Background()

	pgContainer, err := tcpostgres.Run(ctx, "postgres:16-alpine",
		tcpostgres.WithDatabase("billing"),
		tcpostgres.WithUsername("postgres"),
		tcpostgres.WithPassword("postgres"),
		tcpostgres.BasicWaitStrategies(),
	)
	require.NoError(t, err)
	defer pgContainer.Terminate(ctx)

	dsn, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err)
	require.NoError(t, billingdb.Migrate(dsn, "../../migrations"))

	gormDB, err := billingdb.Connect(dsn)
	require.NoError(t, err)

	t.Run("BudgetRepository", func(t *testing.T) {
		repo := billingdb.NewBudgetRepository(gormDB)
		outboxRepo := billingdb.NewOutboxRepository(gormDB)

		b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "svc", AmountCents: 500}}, "BRL")
		ev, err := messaging.NewEvent("budget.generated", "corr-1", "", map[string]string{"id": b.ID.String()})
		require.NoError(t, err)

		require.NoError(t, repo.Save(ctx, b, &ev))

		found, err := repo.FindByID(ctx, b.ID)
		require.NoError(t, err)
		require.Equal(t, b.ID, found.ID)
		require.Equal(t, entities.BudgetPending, found.Status)
		require.Len(t, found.Items, 1)

		rows, err := outboxRepo.FetchUnpublished(ctx, 10)
		require.NoError(t, err)
		found2 := false
		for _, row := range rows {
			if row.Event.EventName == "budget.generated" {
				found2 = true
			}
		}
		require.True(t, found2, "expected outbox row written in the same transaction as Save")

		require.NoError(t, repo.Save(ctx, b, nil))

		_, err = repo.FindByID(ctx, uuid.New())
		require.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("PaymentRepository", func(t *testing.T) {
		repo := billingdb.NewPaymentRepository(gormDB)
		budgetRepo := billingdb.NewBudgetRepository(gormDB)

		b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "svc", AmountCents: 1000}}, "BRL")
		require.NoError(t, budgetRepo.Save(ctx, b, nil))

		p := entities.NewPayment(b.ID, 1000, "pref-repo-test")
		require.NoError(t, repo.Save(ctx, p, nil))

		found, err := repo.FindByID(ctx, p.ID)
		require.NoError(t, err)
		require.Equal(t, p.ID, found.ID)

		byPref, err := repo.FindByPreferenceID(ctx, "pref-repo-test")
		require.NoError(t, err)
		require.Equal(t, p.ID, byPref.ID)

		_, err = repo.FindByID(ctx, uuid.New())
		require.ErrorIs(t, err, repositories.ErrNotFound)

		_, err = repo.FindByPreferenceID(ctx, "does-not-exist")
		require.ErrorIs(t, err, repositories.ErrNotFound)
	})

	t.Run("IdempotencyRepository", func(t *testing.T) {
		repo := billingdb.NewIdempotencyRepository(gormDB)

		_, err := repo.Get(ctx, "missing-key")
		require.ErrorIs(t, err, repositories.ErrNotFound)

		rec := &repositories.IdempotencyRecord{
			Key:          "idem-key-1",
			RequestHash:  "hash-1",
			ResponseBody: []byte(`{"ok":true}`),
			StatusCode:   201,
			ExpiresAt:    time.Now().UTC().Add(time.Hour),
		}
		require.NoError(t, repo.Save(ctx, rec))

		got, err := repo.Get(ctx, "idem-key-1")
		require.NoError(t, err)
		require.Equal(t, rec.RequestHash, got.RequestHash)
		require.Equal(t, rec.StatusCode, got.StatusCode)
		require.JSONEq(t, `{"ok":true}`, string(got.ResponseBody))
	})

	t.Run("ProcessedEventRepository", func(t *testing.T) {
		repo := billingdb.NewProcessedEventRepository(gormDB)
		eventID := uuid.New()

		processed, err := repo.IsProcessed(ctx, eventID)
		require.NoError(t, err)
		require.False(t, processed)

		require.NoError(t, repo.MarkProcessed(ctx, eventID))

		processed, err = repo.IsProcessed(ctx, eventID)
		require.NoError(t, err)
		require.True(t, processed)
	})
}
