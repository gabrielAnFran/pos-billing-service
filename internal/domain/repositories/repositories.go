package repositories

import (
	"context"
	"errors"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
)

var ErrNotFound = errors.New("entity not found")

// BudgetRepository persists Budget aggregates. Save writes the entity and,
// when outboxEvent is non-nil, an outbox row in the same DB transaction.
type BudgetRepository interface {
	Save(ctx context.Context, budget *entities.Budget, outboxEvent *messaging.Event) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Budget, error)
}

// PaymentRepository persists Payment aggregates, same transactional Save pattern.
type PaymentRepository interface {
	Save(ctx context.Context, payment *entities.Payment, outboxEvent *messaging.Event) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Payment, error)
	FindByPreferenceID(ctx context.Context, preferenceID string) (*entities.Payment, error)
}

type OutboxRepository interface {
	FetchUnpublished(ctx context.Context, limit int) ([]OutboxRow, error)
	MarkPublished(ctx context.Context, ids []int64) error
}

type OutboxRow struct {
	ID    int64
	Event messaging.Event
}

type IdempotencyRepository interface {
	Get(ctx context.Context, key string) (*IdempotencyRecord, error)
	Save(ctx context.Context, rec *IdempotencyRecord) error
}

type IdempotencyRecord struct {
	Key          string
	RequestHash  string
	ResponseBody []byte
	StatusCode   int
	ExpiresAt    time.Time
}

type ProcessedEventRepository interface {
	IsProcessed(ctx context.Context, eventID uuid.UUID) (bool, error)
	MarkProcessed(ctx context.Context, eventID uuid.UUID) error
}
