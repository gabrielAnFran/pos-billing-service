package entities

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidPaymentTransition = errors.New("invalid payment status transition")

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "PENDING"
	PaymentConfirmed PaymentStatus = "CONFIRMED"
	PaymentFailed    PaymentStatus = "FAILED"
	PaymentRefunded  PaymentStatus = "REFUNDED"
)

type Payment struct {
	ID             uuid.UUID
	BudgetID       uuid.UUID
	MPPreferenceID string
	MPPaymentID    string
	AmountCents    int64
	Status         PaymentStatus
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func NewPayment(budgetID uuid.UUID, amountCents int64, mpPreferenceID string) *Payment {
	now := time.Now().UTC()
	return &Payment{
		ID:             uuid.New(),
		BudgetID:       budgetID,
		MPPreferenceID: mpPreferenceID,
		AmountCents:    amountCents,
		Status:         PaymentPending,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}

func (p *Payment) Confirm(mpPaymentID string) error {
	if p.Status != PaymentPending {
		return ErrInvalidPaymentTransition
	}
	p.MPPaymentID = mpPaymentID
	p.Status = PaymentConfirmed
	p.UpdatedAt = time.Now().UTC()
	return nil
}

func (p *Payment) Fail(mpPaymentID string) error {
	if p.Status != PaymentPending {
		return ErrInvalidPaymentTransition
	}
	p.MPPaymentID = mpPaymentID
	p.Status = PaymentFailed
	p.UpdatedAt = time.Now().UTC()
	return nil
}

func (p *Payment) Refund() error {
	if p.Status != PaymentConfirmed {
		return ErrInvalidPaymentTransition
	}
	p.Status = PaymentRefunded
	p.UpdatedAt = time.Now().UTC()
	return nil
}
