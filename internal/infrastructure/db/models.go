package db

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type BudgetModel struct {
	ID          uuid.UUID `gorm:"column:id;primaryKey"`
	OSID        uuid.UUID `gorm:"column:os_id"`
	AmountCents int64     `gorm:"column:amount_cents"`
	Currency    string    `gorm:"column:currency"`
	Items       datatypes.JSON
	Status      string `gorm:"column:status"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (BudgetModel) TableName() string { return "budgets" }

type PaymentModel struct {
	ID             uuid.UUID `gorm:"column:id;primaryKey"`
	BudgetID       uuid.UUID `gorm:"column:budget_id"`
	MPPreferenceID string    `gorm:"column:mp_preference_id"`
	MPPaymentID    string    `gorm:"column:mp_payment_id"`
	AmountCents    int64     `gorm:"column:amount_cents"`
	Status         string    `gorm:"column:status"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (PaymentModel) TableName() string { return "payments" }

type OutboxModel struct {
	ID          int64 `gorm:"primaryKey"`
	EventID     uuid.UUID
	AggregateID uuid.UUID
	EventName   string
	Payload     datatypes.JSON
	Headers     datatypes.JSON
	CreatedAt   time.Time
	PublishedAt *time.Time
}

func (OutboxModel) TableName() string { return "outbox" }

type IdempotencyKeyModel struct {
	Key          string `gorm:"primaryKey"`
	RequestHash  string
	ResponseBody datatypes.JSON
	StatusCode   int
	ExpiresAt    time.Time
}

func (IdempotencyKeyModel) TableName() string { return "idempotency_keys" }

type ProcessedEventModel struct {
	EventID     uuid.UUID `gorm:"primaryKey"`
	ProcessedAt time.Time
}

func (ProcessedEventModel) TableName() string { return "processed_events" }
