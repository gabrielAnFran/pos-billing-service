package usecases

import (
	"context"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateBudgetUseCase_Handle(t *testing.T) {
	budgets := newFakeBudgetRepo()
	processed := newFakeProcessedRepo()
	uc := NewGenerateBudgetUseCase(budgets, processed)

	osID := uuid.New()
	ev, err := messaging.NewEvent(events.GenerateBudgetCommand, "corr-1", "", events.GenerateBudgetCommandPayload{
		OSID:       osID.String(),
		CustomerID: uuid.NewString(),
	})
	require.NoError(t, err)

	require.NoError(t, uc.Handle(context.Background(), ev))

	require.Len(t, budgets.budgets, 1)
	require.Len(t, budgets.publishedEvs, 1)
	assert.Equal(t, events.BudgetGenerated, budgets.publishedEvs[0].EventName)
}

func TestGenerateBudgetUseCase_Handle_IdempotentOnRepeat(t *testing.T) {
	budgets := newFakeBudgetRepo()
	processed := newFakeProcessedRepo()
	uc := NewGenerateBudgetUseCase(budgets, processed)

	osID := uuid.New()
	ev, err := messaging.NewEvent(events.GenerateBudgetCommand, "corr-1", "", events.GenerateBudgetCommandPayload{
		OSID: osID.String(),
	})
	require.NoError(t, err)

	require.NoError(t, uc.Handle(context.Background(), ev))
	require.NoError(t, uc.Handle(context.Background(), ev))

	assert.Len(t, budgets.budgets, 1)
	assert.Len(t, budgets.publishedEvs, 1)
}
