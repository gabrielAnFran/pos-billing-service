//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/application/usecases"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	billingdb "github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/db"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	testcontainers "github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcrabbitmq "github.com/testcontainers/testcontainers-go/modules/rabbitmq"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestGenerateBudget_OutboxToRabbitMQ exercises the full outbox pattern:
// GenerateBudgetCommand handling writes an outbox row transactionally, and
// the dispatcher publishes it to a real RabbitMQ, where we assert it arrives.
func TestGenerateBudget_OutboxToRabbitMQ(t *testing.T) {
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

	rmqContainer, err := tcrabbitmq.Run(ctx, "rabbitmq:3.13-management-alpine",
		testcontainers.WithWaitStrategy(wait.ForLog("Server startup complete").WithStartupTimeout(60*time.Second)),
	)
	require.NoError(t, err)
	defer rmqContainer.Terminate(ctx)

	amqpURL, err := rmqContainer.AmqpURL(ctx)
	require.NoError(t, err)

	amqpConn, err := messaging.Dial(amqpURL)
	require.NoError(t, err)
	defer amqpConn.Close()

	// Bind a throwaway queue to capture BudgetGenerated for assertion.
	q, err := amqpConn.Channel().QueueDeclare("test.assert.q", true, false, false, false, nil)
	require.NoError(t, err)
	require.NoError(t, amqpConn.Channel().QueueBind(q.Name, events.BudgetGenerated, messaging.EventsExchange, false, nil))

	budgetRepo := billingdb.NewBudgetRepository(gormDB)
	processedRepo := billingdb.NewProcessedEventRepository(gormDB)
	outboxRepo := billingdb.NewOutboxRepository(gormDB)

	uc := usecases.NewGenerateBudgetUseCase(budgetRepo, processedRepo)
	osID := uuid.New()
	inEv, err := messaging.NewEvent(events.GenerateBudgetCommand, "corr-1", "", events.GenerateBudgetCommandPayload{
		OSID: osID.String(),
	})
	require.NoError(t, err)
	require.NoError(t, uc.Handle(ctx, inEv))

	rows, err := outboxRepo.FetchUnpublished(ctx, 10)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, events.BudgetGenerated, rows[0].Event.EventName)

	require.NoError(t, amqpConn.Publish(ctx, rows[0].Event))
	require.NoError(t, outboxRepo.MarkPublished(ctx, []int64{rows[0].ID}))

	msgs, err := amqpConn.Channel().Consume(q.Name, "", true, false, false, false, nil)
	require.NoError(t, err)

	select {
	case d := <-msgs:
		var received messaging.Event
		require.NoError(t, json.Unmarshal(d.Body, &received))
		require.Equal(t, events.BudgetGenerated, received.EventName)
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for BudgetGenerated on RabbitMQ")
	}
}
