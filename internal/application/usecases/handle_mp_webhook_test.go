package usecases

import (
	"context"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHandleMPWebhookUseCase_Handle_Approved(t *testing.T) {
	budgets := newFakeBudgetRepo()
	payments := newFakePaymentRepo()
	b := seedBudget(t, budgets)
	p := entities.NewPayment(b.ID, b.AmountCents, "pref-1")
	require.NoError(t, payments.Save(context.Background(), p, nil))

	mpClient := &fakeMPClient{getPaymentStatus: "approved", getPaymentExtRef: "pref-1"}
	uc := NewHandleMPWebhookUseCase(payments, budgets, mpClient)

	require.NoError(t, uc.Handle(context.Background(), "mp-payment-1", "corr-1"))

	updated, err := payments.FindByID(context.Background(), p.ID)
	require.NoError(t, err)
	assert.Equal(t, entities.PaymentConfirmed, updated.Status)
	assert.Equal(t, "mp-payment-1", updated.MPPaymentID)
	require.Len(t, payments.publishedEvs, 1)
	assert.Equal(t, events.PaymentConfirmed, payments.publishedEvs[0].EventName)
}

func TestHandleMPWebhookUseCase_Handle_Rejected(t *testing.T) {
	budgets := newFakeBudgetRepo()
	payments := newFakePaymentRepo()
	b := seedBudget(t, budgets)
	p := entities.NewPayment(b.ID, b.AmountCents, "pref-1")
	require.NoError(t, payments.Save(context.Background(), p, nil))

	mpClient := &fakeMPClient{getPaymentStatus: "rejected", getPaymentExtRef: "pref-1"}
	uc := NewHandleMPWebhookUseCase(payments, budgets, mpClient)

	require.NoError(t, uc.Handle(context.Background(), "mp-payment-1", "corr-1"))

	updated, err := payments.FindByID(context.Background(), p.ID)
	require.NoError(t, err)
	assert.Equal(t, entities.PaymentFailed, updated.Status)
	require.Len(t, payments.publishedEvs, 1)
	assert.Equal(t, events.PaymentFailed, payments.publishedEvs[0].EventName)
}

func TestHandleMPWebhookUseCase_Handle_UnknownPreference(t *testing.T) {
	budgets := newFakeBudgetRepo()
	payments := newFakePaymentRepo()
	mpClient := &fakeMPClient{getPaymentStatus: "approved", getPaymentExtRef: "does-not-exist"}
	uc := NewHandleMPWebhookUseCase(payments, budgets, mpClient)

	err := uc.Handle(context.Background(), "mp-payment-1", "corr-1")
	assert.Error(t, err)
}
