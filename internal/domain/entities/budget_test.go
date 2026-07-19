package entities

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestBudget() *Budget {
	return NewBudget(uuid.New(), []BudgetItem{{Description: "x", AmountCents: 1000}}, "BRL")
}

func TestNewBudget(t *testing.T) {
	b := newTestBudget()
	assert.Equal(t, BudgetPending, b.Status)
	assert.Equal(t, int64(1000), b.AmountCents)
}

func TestBudget_Approve_FromPending(t *testing.T) {
	b := newTestBudget()
	require.NoError(t, b.Approve())
	assert.Equal(t, BudgetApproved, b.Status)
}

func TestBudget_Approve_InvalidFromNonPending(t *testing.T) {
	b := newTestBudget()
	require.NoError(t, b.Approve())
	err := b.Approve()
	assert.ErrorIs(t, err, ErrInvalidBudgetTransition)
}

func TestBudget_Reject_FromPending(t *testing.T) {
	b := newTestBudget()
	require.NoError(t, b.Reject())
	assert.Equal(t, BudgetRejected, b.Status)
}

func TestBudget_Reject_InvalidFromNonPending(t *testing.T) {
	b := newTestBudget()
	require.NoError(t, b.Reject())
	err := b.Reject()
	assert.ErrorIs(t, err, ErrInvalidBudgetTransition)
}

func TestBudget_Cancel_FromPending(t *testing.T) {
	b := newTestBudget()
	require.NoError(t, b.Cancel())
	assert.Equal(t, BudgetCancelled, b.Status)
}

func TestBudget_Cancel_FromApproved(t *testing.T) {
	b := newTestBudget()
	require.NoError(t, b.Approve())
	require.NoError(t, b.Cancel())
	assert.Equal(t, BudgetCancelled, b.Status)
}

func TestBudget_Cancel_InvalidFromRejected(t *testing.T) {
	b := newTestBudget()
	require.NoError(t, b.Reject())
	err := b.Cancel()
	assert.ErrorIs(t, err, ErrInvalidBudgetTransition)
}

func TestBudget_Cancel_InvalidFromCancelled(t *testing.T) {
	b := newTestBudget()
	require.NoError(t, b.Cancel())
	err := b.Cancel()
	assert.ErrorIs(t, err, ErrInvalidBudgetTransition)
}
