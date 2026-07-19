package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestPaymentUseCase_Handle(t *testing.T) {
	payments := newFakePaymentRepo()
	processed := newFakeProcessedRepo()
	mpClient := &fakeMPClient{preferenceID: "pref-abc"}
	uc := NewRequestPaymentUseCase(payments, processed, mpClient)

	budgetID := uuid.New()
	ev, err := messaging.NewEvent(events.RequestPaymentCommand, "corr-1", "", events.RequestPaymentCommandPayload{
		BudgetID:    budgetID.String(),
		AmountCents: 5000,
	})
	require.NoError(t, err)

	require.NoError(t, uc.Handle(context.Background(), ev))

	require.Len(t, payments.payments, 1)
	assert.Equal(t, 1, mpClient.createCalls)
	assert.Empty(t, payments.publishedEvs, "request_payment does not emit an outbox event")

	p, err := payments.FindByPreferenceID(context.Background(), "pref-abc")
	require.NoError(t, err)
	assert.Equal(t, entities.PaymentPending, p.Status)
}

func TestRequestPaymentUseCase_Handle_MPError(t *testing.T) {
	payments := newFakePaymentRepo()
	processed := newFakeProcessedRepo()
	mpClient := &fakeMPClient{createErr: errors.New("mp down")}
	uc := NewRequestPaymentUseCase(payments, processed, mpClient)

	ev, err := messaging.NewEvent(events.RequestPaymentCommand, "corr-1", "", events.RequestPaymentCommandPayload{
		BudgetID:    uuid.NewString(),
		AmountCents: 5000,
	})
	require.NoError(t, err)

	err = uc.Handle(context.Background(), ev)
	assert.Error(t, err)
	assert.Empty(t, payments.payments)
}
