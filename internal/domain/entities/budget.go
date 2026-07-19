package entities

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidBudgetTransition = errors.New("invalid budget status transition")

type BudgetStatus string

const (
	BudgetPending   BudgetStatus = "PENDING"
	BudgetApproved  BudgetStatus = "APPROVED"
	BudgetRejected  BudgetStatus = "REJECTED"
	BudgetCancelled BudgetStatus = "CANCELLED"
)

type BudgetItem struct {
	Description string `json:"description"`
	AmountCents int64  `json:"amount_cents"`
}

type Budget struct {
	ID          uuid.UUID
	OSID        uuid.UUID
	AmountCents int64
	Currency    string
	Items       []BudgetItem
	Status      BudgetStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewBudget creates a PENDING budget from a fixed set of items.
func NewBudget(osID uuid.UUID, items []BudgetItem, currency string) *Budget {
	var total int64
	for _, it := range items {
		total += it.AmountCents
	}
	now := time.Now().UTC()
	return &Budget{
		ID:          uuid.New(),
		OSID:        osID,
		AmountCents: total,
		Currency:    currency,
		Items:       items,
		Status:      BudgetPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (b *Budget) Approve() error {
	if b.Status != BudgetPending {
		return ErrInvalidBudgetTransition
	}
	b.Status = BudgetApproved
	b.UpdatedAt = time.Now().UTC()
	return nil
}

func (b *Budget) Reject() error {
	if b.Status != BudgetPending {
		return ErrInvalidBudgetTransition
	}
	b.Status = BudgetRejected
	b.UpdatedAt = time.Now().UTC()
	return nil
}

func (b *Budget) Cancel() error {
	if b.Status != BudgetPending && b.Status != BudgetApproved {
		return ErrInvalidBudgetTransition
	}
	b.Status = BudgetCancelled
	b.UpdatedAt = time.Now().UTC()
	return nil
}
