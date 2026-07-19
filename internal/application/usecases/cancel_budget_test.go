package usecases

import (
	"context"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCancelBudgetUseCase_Handle(t *testing.T) {
	budgets := newFakeBudgetRepo()
	processed := newFakeProcessedRepo()
	b := seedBudget(t, budgets)
	uc := NewCancelBudgetUseCase(budgets, processed)

	ev, err := messaging.NewEvent(events.CancelBudgetCommand, "corr-1", "", events.CancelBudgetCommandPayload{
		BudgetID: b.ID.String(),
		Reason:   "customer cancelled",
	})
	require.NoError(t, err)

	require.NoError(t, uc.Handle(context.Background(), ev))

	updated, err := budgets.FindByID(context.Background(), b.ID)
	require.NoError(t, err)
	assert.Equal(t, entities.BudgetCancelled, updated.Status)
}

func TestCancelBudgetUseCase_Handle_IdempotentOnRepeat(t *testing.T) {
	budgets := newFakeBudgetRepo()
	processed := newFakeProcessedRepo()
	b := seedBudget(t, budgets)
	uc := NewCancelBudgetUseCase(budgets, processed)

	ev, err := messaging.NewEvent(events.CancelBudgetCommand, "corr-1", "", events.CancelBudgetCommandPayload{
		BudgetID: b.ID.String(),
	})
	require.NoError(t, err)

	require.NoError(t, uc.Handle(context.Background(), ev))
	require.NoError(t, uc.Handle(context.Background(), ev))
	assert.Len(t, budgets.publishedEvs, 1)
}
