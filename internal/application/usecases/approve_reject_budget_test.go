package usecases

import (
	"context"
	"testing"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/events"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedBudget(t *testing.T, repo *fakeBudgetRepo) *entities.Budget {
	t.Helper()
	b := entities.NewBudget(uuid.New(), []entities.BudgetItem{{Description: "x", AmountCents: 100}}, "BRL")
	require.NoError(t, repo.Save(context.Background(), b, nil))
	return b
}

func TestApproveBudgetUseCase_Handle(t *testing.T) {
	budgets := newFakeBudgetRepo()
	b := seedBudget(t, budgets)
	uc := NewApproveBudgetUseCase(budgets)

	updated, err := uc.Handle(context.Background(), b.ID, "manager-1", "corr-1")
	require.NoError(t, err)
	assert.Equal(t, entities.BudgetApproved, updated.Status)
	require.Len(t, budgets.publishedEvs, 1)
	assert.Equal(t, events.BudgetApproved, budgets.publishedEvs[0].EventName)
}

func TestApproveBudgetUseCase_Handle_NotFound(t *testing.T) {
	budgets := newFakeBudgetRepo()
	uc := NewApproveBudgetUseCase(budgets)
	_, err := uc.Handle(context.Background(), uuid.New(), "manager-1", "corr-1")
	assert.Error(t, err)
}

func TestApproveBudgetUseCase_Handle_InvalidTransition(t *testing.T) {
	budgets := newFakeBudgetRepo()
	b := seedBudget(t, budgets)
	uc := NewApproveBudgetUseCase(budgets)
	_, err := uc.Handle(context.Background(), b.ID, "manager-1", "corr-1")
	require.NoError(t, err)
	_, err = uc.Handle(context.Background(), b.ID, "manager-1", "corr-1")
	assert.ErrorIs(t, err, entities.ErrInvalidBudgetTransition)
}

func TestRejectBudgetUseCase_Handle(t *testing.T) {
	budgets := newFakeBudgetRepo()
	b := seedBudget(t, budgets)
	uc := NewRejectBudgetUseCase(budgets)

	updated, err := uc.Handle(context.Background(), b.ID, "too expensive", "corr-1")
	require.NoError(t, err)
	assert.Equal(t, entities.BudgetRejected, updated.Status)
	require.Len(t, budgets.publishedEvs, 1)
	assert.Equal(t, events.BudgetRejected, budgets.publishedEvs[0].EventName)
}
