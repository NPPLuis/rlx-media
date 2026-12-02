package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
)

// OutboxRepository stores events until the relay publishes them.
type OutboxRepository struct{ db *gorm.DB }

func (r *OutboxRepository) Create(ctx context.Context, event *models.OutboxEvent) error {
	return translate(r.db.WithContext(ctx).Create(event).Error)
}

// LockUnpublished returns the oldest unpublished events and locks them for
// the current transaction, skipping rows another relay already holds.
func (r *OutboxRepository) LockUnpublished(ctx context.Context, limit int) ([]models.OutboxEvent, error) {
	var events []models.OutboxEvent
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("published_at IS NULL").
		Order("created_at ASC, id ASC").
		Limit(limit).
		Find(&events).Error
	return events, translate(err)
}

func (r *OutboxRepository) MarkPublished(ctx context.Context, ids []uuid.UUID, at time.Time) error {
	return translate(r.db.WithContext(ctx).Model(&models.OutboxEvent{}).
		Where("id IN ?", ids).
		Update("published_at", at).Error)
}
