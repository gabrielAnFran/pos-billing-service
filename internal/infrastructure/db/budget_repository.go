package db

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BudgetRepository struct {
	db *gorm.DB
}

func NewBudgetRepository(db *gorm.DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

func budgetToModel(b *entities.Budget) (*BudgetModel, error) {
	items, err := json.Marshal(b.Items)
	if err != nil {
		return nil, err
	}
	return &BudgetModel{
		ID:          b.ID,
		OSID:        b.OSID,
		AmountCents: b.AmountCents,
		Currency:    b.Currency,
		Items:       items,
		Status:      string(b.Status),
		CreatedAt:   b.CreatedAt,
		UpdatedAt:   b.UpdatedAt,
	}, nil
}

func modelToBudget(m *BudgetModel) (*entities.Budget, error) {
	var items []entities.BudgetItem
	if err := json.Unmarshal(m.Items, &items); err != nil {
		return nil, err
	}
	return &entities.Budget{
		ID:          m.ID,
		OSID:        m.OSID,
		AmountCents: m.AmountCents,
		Currency:    m.Currency,
		Items:       items,
		Status:      entities.BudgetStatus(m.Status),
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}, nil
}

func (r *BudgetRepository) Save(ctx context.Context, budget *entities.Budget, outboxEvent *messaging.Event) error {
	model, err := budgetToModel(budget)
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(model).Error; err != nil {
			return err
		}
		if outboxEvent != nil {
			if err := insertOutbox(tx, budget.ID, *outboxEvent); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *BudgetRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Budget, error) {
	var m BudgetModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repositories.ErrNotFound
		}
		return nil, err
	}
	return modelToBudget(&m)
}

func insertOutbox(tx *gorm.DB, aggregateID uuid.UUID, ev messaging.Event) error {
	payload, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	headers, err := json.Marshal(map[string]any{"x-correlation-id": ev.CorrelationID})
	if err != nil {
		return err
	}
	row := OutboxModel{
		EventID:     uuid.MustParse(ev.EventID),
		AggregateID: aggregateID,
		EventName:   ev.EventName,
		Payload:     payload,
		Headers:     headers,
		CreatedAt:   ev.OccurredAt,
	}
	return tx.Create(&row).Error
}
