package repositories

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

// UserRepository keeps the local copy of the auth accounts.
type UserRepository struct{ db *gorm.DB }

// Upsert stores the account unless the stored copy is newer, which happens
// when an old event is redelivered after a newer one.
func (r *UserRepository) Upsert(ctx context.Context, user *models.User) error {
	db := r.db.WithContext(ctx)
	// An email belongs to one account at a time. A stale row holding it
	// (its delete event not seen yet) would block the insert.
	if err := db.Where("email = ? AND id <> ?", user.Email, user.ID).Delete(&models.User{}).Error; err != nil {
		return translate(err)
	}
	return translate(db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"email", "name", "avatar_url", "updated_at"}),
		Where: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: "users.updated_at <= excluded.updated_at"},
		}},
	}).Create(user).Error)
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &user, nil
}

// FindByEmail matches the email case-insensitively.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := r.db.WithContext(ctx).First(&user, "lower(email) = ?", strings.ToLower(strings.TrimSpace(email))).Error
	if err != nil {
		return nil, translate(err)
	}
	return &user, nil
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.User{}, "id = ?", id).Error)
}

// ProcessedEventRepository remembers consumed event IDs.
type ProcessedEventRepository struct{ db *gorm.DB }

// Record stores the event ID. It reports false when the ID was already
// recorded, which means the event is a redelivery.
func (r *ProcessedEventRepository) Record(ctx context.Context, id uuid.UUID, at time.Time) (bool, error) {
	res := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		Create(&models.ProcessedEvent{ID: id, ProcessedAt: at})
	return res.RowsAffected == 1, translate(res.Error)
}
