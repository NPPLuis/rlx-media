package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// newestFirst orders the events of one card. IDs are UUIDv7, so they settle
// two events of the same microsecond.
const newestFirst = "created_at DESC, id DESC"

// EventRepository reads and writes the actions on cards.
type EventRepository struct{ db *gorm.DB }

func (r *EventRepository) Create(ctx context.Context, event *models.CardEvent) error {
	return translate(r.db.WithContext(ctx).Create(event).Error)
}

func (r *EventRepository) Find(ctx context.Context, id uuid.UUID) (*models.CardEvent, error) {
	return firstEvent(r.db.WithContext(ctx).Where("id = ?", id))
}

// FindByKey returns the event that was made with an idempotency key, on any
// card of the brand.
func (r *EventRepository) FindByKey(ctx context.Context, brandID, key uuid.UUID) (*models.CardEvent, error) {
	return firstEvent(r.db.WithContext(ctx).
		Where("idempotency_key = ? AND card_id IN (SELECT id FROM cards WHERE brand_id = ?)", key, brandID))
}

// Latest returns the card's most recent event that was not undone.
func (r *EventRepository) Latest(ctx context.Context, cardID uuid.UUID) (*models.CardEvent, error) {
	return firstEvent(r.db.WithContext(ctx).Where("card_id = ? AND undone_at IS NULL", cardID).Order(newestFirst))
}

func firstEvent(q *gorm.DB) (*models.CardEvent, error) {
	var event models.CardEvent
	if err := q.Take(&event).Error; err != nil {
		return nil, translate(err)
	}
	return &event, nil
}

// Recent returns the card's most recent events, undone ones included.
func (r *EventRepository) Recent(ctx context.Context, cardID uuid.UUID, limit int) ([]models.CardEvent, error) {
	var events []models.CardEvent
	err := r.db.WithContext(ctx).Where("card_id = ?", cardID).Order(newestFirst).Limit(limit).Find(&events).Error
	return events, translate(err)
}

// StampsSince returns the card's stamp events from the given time on that
// were not undone.
func (r *EventRepository) StampsSince(ctx context.Context, cardID uuid.UUID, since time.Time) ([]models.CardEvent, error) {
	var events []models.CardEvent
	err := r.db.WithContext(ctx).
		Where("card_id = ? AND type = ? AND undone_at IS NULL AND created_at >= ?", cardID, models.EventStamp, since).
		Find(&events).Error
	return events, translate(err)
}

func (r *EventRepository) MarkUndone(ctx context.Context, id uuid.UUID, at time.Time) error {
	return translate(r.db.WithContext(ctx).Model(&models.CardEvent{}).Where("id = ?", id).UpdateColumn("undone_at", at).Error)
}

// RewardRepository reads and writes the rewards cards have earned.
type RewardRepository struct{ db *gorm.DB }

func (r *RewardRepository) Create(ctx context.Context, rewards []models.CardReward) error {
	if len(rewards) == 0 {
		return nil
	}
	return translate(r.db.WithContext(ctx).Create(&rewards).Error)
}

// Unused returns the card's rewards that were not given yet, the oldest
// first.
func (r *RewardRepository) Unused(ctx context.Context, cardID uuid.UUID) ([]models.CardReward, error) {
	var rewards []models.CardReward
	err := r.db.WithContext(ctx).Where("card_id = ? AND claimed_event_id IS NULL", cardID).Order("id").Find(&rewards).Error
	return rewards, translate(err)
}

// CountUnused returns how many unused rewards each card has. A card without
// any is not in the map.
func (r *RewardRepository) CountUnused(ctx context.Context, cardIDs []uuid.UUID) (map[uuid.UUID]int, error) {
	counts := make(map[uuid.UUID]int, len(cardIDs))
	if len(cardIDs) == 0 {
		return counts, nil
	}
	var rows []struct {
		CardID uuid.UUID
		Count  int
	}
	err := r.db.WithContext(ctx).Model(&models.CardReward{}).
		Select("card_id, count(*) AS count").
		Where("card_id IN ? AND claimed_event_id IS NULL", cardIDs).
		Group("card_id").Scan(&rows).Error
	for _, row := range rows {
		counts[row.CardID] = row.Count
	}
	return counts, translate(err)
}

// LastClaim returns the event that gave the last of the card's rewards, nil
// when none was given.
func (r *RewardRepository) LastClaim(ctx context.Context, cardID uuid.UUID) (*uuid.UUID, error) {
	var claims []uuid.UUID
	err := r.db.WithContext(ctx).Model(&models.CardReward{}).
		Where("card_id = ? AND claimed_event_id IS NOT NULL", cardID).
		Order("claimed_event_id DESC").Limit(1).Pluck("claimed_event_id", &claims).Error
	if err != nil || len(claims) == 0 {
		return nil, translate(err)
	}
	return &claims[0], nil
}

// ForEvents returns the rewards the events earned or gave, the oldest first.
func (r *RewardRepository) ForEvents(ctx context.Context, eventIDs []uuid.UUID) ([]models.CardReward, error) {
	var rewards []models.CardReward
	if len(eventIDs) == 0 {
		return rewards, nil
	}
	err := r.db.WithContext(ctx).
		Where("earned_event_id IN ? OR claimed_event_id IN ?", eventIDs, eventIDs).
		Order("id").Find(&rewards).Error
	return rewards, translate(err)
}

// Claim marks the reward as given by a claim event.
func (r *RewardRepository) Claim(ctx context.Context, id, eventID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Model(&models.CardReward{}).Where("id = ?", id).UpdateColumn("claimed_event_id", eventID).Error)
}

// Unclaim takes back the reward a claim event gave.
func (r *RewardRepository) Unclaim(ctx context.Context, eventID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Model(&models.CardReward{}).Where("claimed_event_id = ?", eventID).UpdateColumn("claimed_event_id", nil).Error)
}

// DeleteEarned removes the rewards a stamp event earned.
func (r *RewardRepository) DeleteEarned(ctx context.Context, eventID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.CardReward{}, "earned_event_id = ?", eventID).Error)
}
