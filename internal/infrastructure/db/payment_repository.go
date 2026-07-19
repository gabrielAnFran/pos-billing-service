package db

import (
	"context"
	"errors"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/entities"
	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func paymentToModel(p *entities.Payment) *PaymentModel {
	return &PaymentModel{
		ID:             p.ID,
		BudgetID:       p.BudgetID,
		MPPreferenceID: p.MPPreferenceID,
		MPPaymentID:    p.MPPaymentID,
		AmountCents:    p.AmountCents,
		Status:         string(p.Status),
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
	}
}

func modelToPayment(m *PaymentModel) *entities.Payment {
	return &entities.Payment{
		ID:             m.ID,
		BudgetID:       m.BudgetID,
		MPPreferenceID: m.MPPreferenceID,
		MPPaymentID:    m.MPPaymentID,
		AmountCents:    m.AmountCents,
		Status:         entities.PaymentStatus(m.Status),
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

func (r *PaymentRepository) Save(ctx context.Context, payment *entities.Payment, outboxEvent *messaging.Event) error {
	model := paymentToModel(payment)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(model).Error; err != nil {
			return err
		}
		if outboxEvent != nil {
			if err := insertOutbox(tx, payment.ID, *outboxEvent); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *PaymentRepository) FindByID(ctx context.Context, id uuid.UUID) (*entities.Payment, error) {
	var m PaymentModel
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repositories.ErrNotFound
		}
		return nil, err
	}
	return modelToPayment(&m), nil
}

func (r *PaymentRepository) FindByPreferenceID(ctx context.Context, preferenceID string) (*entities.Payment, error) {
	var m PaymentModel
	if err := r.db.WithContext(ctx).First(&m, "mp_preference_id = ?", preferenceID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repositories.ErrNotFound
		}
		return nil, err
	}
	return modelToPayment(&m), nil
}
