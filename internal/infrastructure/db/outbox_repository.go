package db

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gabrielAnFran/pos-billing-service/internal/domain/repositories"
	"github.com/gabrielAnFran/pos-billing-service/internal/infrastructure/messaging"
	"gorm.io/gorm"
)

type OutboxRepository struct {
	db *gorm.DB
}

func NewOutboxRepository(db *gorm.DB) *OutboxRepository {
	return &OutboxRepository{db: db}
}

func (r *OutboxRepository) FetchUnpublished(ctx context.Context, limit int) ([]repositories.OutboxRow, error) {
	var rows []OutboxModel
	if err := r.db.WithContext(ctx).
		Where("published_at IS NULL").
		Order("created_at ASC").
		Limit(limit).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]repositories.OutboxRow, 0, len(rows))
	for _, row := range rows {
		var ev messaging.Event
		if err := json.Unmarshal(row.Payload, &ev); err != nil {
			return nil, err
		}
		out = append(out, repositories.OutboxRow{ID: row.ID, Event: ev})
	}
	return out, nil
}

func (r *OutboxRepository) MarkPublished(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	now := time.Now().UTC()
	return r.db.WithContext(ctx).
		Model(&OutboxModel{}).
		Where("id IN ?", ids).
		Update("published_at", now).Error
}
