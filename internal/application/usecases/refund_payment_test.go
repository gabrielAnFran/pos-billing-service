package usecases

import (
	"context"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedConfirmedPayment(t *testing.T, repo *fakePaymentRepo) *entities.Payment {
	t.Helper()
	p := entities.NewPayment(uuid.New(), 5000, "pref-1")
	require.NoError(t, p.Confirm("mp-1"))
	require.NoError(t, repo.Save(context.Background(), p, nil))
	return p
}

func TestRefundPaymentUseCase_Handle(t *testing.T) {
	payments := newFakePaymentRepo()
	processed := newFakeProcessedRepo()
	p := seedConfirmedPayment(t, payments)
	mpClient := &fakeMPClient{}
	uc := NewRefundPaymentUseCase(payments, processed, mpClient)

	ev, err := messaging.NewEvent(events.RefundPaymentCommand, "corr-1", "", events.RefundPaymentCommandPayload{
		PaymentID:   p.ID.String(),
		MPPaymentID: "mp-1",
		Reason:      "customer request",
	})
	require.NoError(t, err)

	require.NoError(t, uc.Handle(context.Background(), ev))

	updated, err := payments.FindByID(context.Background(), p.ID)
	require.NoError(t, err)
	assert.Equal(t, entities.PaymentRefunded, updated.Status)
	require.Len(t, payments.publishedEvs, 1)
	assert.Equal(t, events.PaymentRefunded, payments.publishedEvs[0].EventName)
	assert.Equal(t, []string{"mp-1"}, mpClient.refundCalls)
}

func TestRefundPaymentUseCase_Handle_InvalidTransition(t *testing.T) {
	payments := newFakePaymentRepo()
	processed := newFakeProcessedRepo()
	p := entities.NewPayment(uuid.New(), 5000, "pref-1")
	require.NoError(t, payments.Save(context.Background(), p, nil))
	mpClient := &fakeMPClient{}
	uc := NewRefundPaymentUseCase(payments, processed, mpClient)

	ev, err := messaging.NewEvent(events.RefundPaymentCommand, "corr-1", "", events.RefundPaymentCommandPayload{
		PaymentID:   p.ID.String(),
		MPPaymentID: "mp-1",
	})
	require.NoError(t, err)

	err = uc.Handle(context.Background(), ev)
	assert.ErrorIs(t, err, entities.ErrInvalidPaymentTransition)
}
