package db

import (
	"context"
	"errors"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"gorm.io/gorm"
)

type IdempotencyRepository struct {
	db *gorm.DB
}

func NewIdempotencyRepository(db *gorm.DB) *IdempotencyRepository {
	return &IdempotencyRepository{db: db}
}

func (r *IdempotencyRepository) Get(ctx context.Context, key string) (*repositories.IdempotencyRecord, error) {
	var m IdempotencyKeyModel
	if err := r.db.WithContext(ctx).First(&m, "key = ?", key).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, repositories.ErrNotFound
		}
		return nil, err
	}
	return &repositories.IdempotencyRecord{
		Key:          m.Key,
		RequestHash:  m.RequestHash,
		ResponseBody: m.ResponseBody,
		StatusCode:   m.StatusCode,
		ExpiresAt:    m.ExpiresAt,
	}, nil
}

func (r *IdempotencyRepository) Save(ctx context.Context, rec *repositories.IdempotencyRecord) error {
	m := IdempotencyKeyModel{
		Key:          rec.Key,
		RequestHash:  rec.RequestHash,
		ResponseBody: rec.ResponseBody,
		StatusCode:   rec.StatusCode,
		ExpiresAt:    rec.ExpiresAt,
	}
	return r.db.WithContext(ctx).Save(&m).Error
}
