//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/require"
	testcontainers "github.com/testcontainers/testcontainers-go"
	tcrabbitmq "github.com/testcontainers/testcontainers-go/modules/rabbitmq"
	"github.com/testcontainers/testcontainers-go/wait"
)

// TestMessaging_Conn exercises the shared AMQP helper against a real
// RabbitMQ: DeclareServiceQueue's topology, a publish/consume roundtrip
// through Conn.Consume, a forced handler failure being retried, and a
// message that exhausts MaxRetries landing on the DLQ.
func TestMessaging_Conn(t *testing.T) {
	ctx := context.Background()

	rmqContainer, err := tcrabbitmq.Run(ctx, "rabbitmq:3.13-management-alpine",
		testcontainers.WithWaitStrategy(wait.ForLog("Server startup complete").WithStartupTimeout(60*time.Second)),
	)
	require.NoError(t, err)
	defer rmqContainer.Terminate(ctx)

	amqpURL, err := rmqContainer.AmqpURL(ctx)
	require.NoError(t, err)

	conn, err := messaging.Dial(amqpURL)
	require.NoError(t, err)
	defer conn.Close()

	const eventName = "test.event"

	t.Run("PublishConsumeRoundtrip", func(t *testing.T) {
		svc := "test-svc-roundtrip"
		q, err := conn.DeclareServiceQueue(svc, []string{eventName})
		require.NoError(t, err)
		require.Equal(t, svc+".events.q", q)

		ev, err := messaging.NewEvent(eventName, "corr-roundtrip", "", map[string]string{"k": "v"})
		require.NoError(t, err)
		require.NoError(t, conn.Publish(ctx, ev))

		consumeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		received := make(chan messaging.Event, 1)
		go func() {
			_ = conn.Consume(consumeCtx, svc, func(_ context.Context, got messaging.Event) error {
				received <- got
				cancel()
				return nil
			})
		}()

		select {
		case got := <-received:
			require.Equal(t, eventName, got.EventName)
			require.Equal(t, "corr-roundtrip", got.CorrelationID)
		case <-time.After(10 * time.Second):
			t.Fatal("timed out waiting for published event to be consumed")
		}
	})

	t.Run("HandlerErrorPublishesToRetryQueue", func(t *testing.T) {
		svc := "test-svc-retry"
		_, err := conn.DeclareServiceQueue(svc, []string{eventName})
		require.NoError(t, err)

		ev, err := messaging.NewEvent(eventName, "corr-retry", "", map[string]string{"k": "v2"})
		require.NoError(t, err)
		require.NoError(t, conn.Publish(ctx, ev))

		consumeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		var attempts int32
		go func() {
			_ = conn.Consume(consumeCtx, svc, func(_ context.Context, got messaging.Event) error {
				if got.CorrelationID != "corr-retry" {
					return nil
				}
				atomic.AddInt32(&attempts, 1)
				return errAssertRetry
			})
		}()

		retryMsgs, err := conn.Channel().Consume(svc+".retry.q", "", true, false, false, false, nil)
		require.NoError(t, err)

		select {
		case d := <-retryMsgs:
			var got messaging.Event
			require.NoError(t, json.Unmarshal(d.Body, &got))
			require.Equal(t, "corr-retry", got.CorrelationID)
			require.EqualValues(t, 1, d.Headers["x-retry-count"])
		case <-time.After(10 * time.Second):
			t.Fatal("timed out waiting for failed handler to publish a retry")
		}
		cancel()
		require.GreaterOrEqual(t, atomic.LoadInt32(&attempts), int32(1))
	})

	t.Run("ExhaustsRetriesAndLandsOnDLQ", func(t *testing.T) {
		svc := "test-svc-dlq"
		_, err := conn.DeclareServiceQueue(svc, []string{eventName})
		require.NoError(t, err)

		ev, err := messaging.NewEvent(eventName, "corr-dlq", "", map[string]string{"k": "v3"})
		require.NoError(t, err)
		body, err := json.Marshal(ev)
		require.NoError(t, err)

		// Simulate MaxRetries redeliveries: each call increments x-retry-count
		// by reading it off the (simulated) incoming delivery's headers, as
		// the real Consume loop would after each requeue from the retry queue.
		for count := int32(0); count < int32(messaging.MaxRetries); count++ {
			d := amqp.Delivery{
				ContentType: "application/json",
				Body:        body,
				Headers:     amqp.Table{"x-retry-count": count},
			}
			require.NoError(t, conn.Retry(ctx, svc, d))
		}
		// One more retry beyond MaxRetries publishes straight to the DLQ.
		final := amqp.Delivery{
			ContentType: "application/json",
			Body:        body,
			Headers:     amqp.Table{"x-retry-count": int32(messaging.MaxRetries)},
		}
		require.NoError(t, conn.Retry(ctx, svc, final))

		msgs, err := conn.Channel().Consume(svc+".events.dlq", "", true, false, false, false, nil)
		require.NoError(t, err)

		select {
		case d := <-msgs:
			var got messaging.Event
			require.NoError(t, json.Unmarshal(d.Body, &got))
			require.Equal(t, "corr-dlq", got.CorrelationID)
		case <-time.After(10 * time.Second):
			t.Fatal("timed out waiting for message to land on the DLQ")
		}
	})
}

var errAssertRetry = &retryError{}

type retryError struct{}

func (*retryError) Error() string { return "forced handler failure for retry test" }
