package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
)

// UserRepository reads and writes the copy of the accounts.
type UserRepository struct{ db *gorm.DB }

// Upsert stores the account unless the stored copy is newer, so an event
// that arrives late cannot undo a later change.
func (r *UserRepository) Upsert(ctx context.Context, user *models.User) error {
	return translate(r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "avatar_url", "updated_at"}),
		Where: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: "users.updated_at <= excluded.updated_at"},
		}},
	}).Create(user).Error)
}

// FindMany returns the accounts with the given IDs that are known.
func (r *UserRepository) FindMany(ctx context.Context, ids []uuid.UUID) ([]models.User, error) {
	var users []models.User
	if len(ids) == 0 {
		return users, nil
	}
	return users, translate(r.db.WithContext(ctx).Where("id IN ?", ids).Find(&users).Error)
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.User{}, "id = ?", id).Error)
}

// BrandRepository reads and writes the copy of the brands.
type BrandRepository struct{ db *gorm.DB }

// Upsert stores the brand unless the stored copy is newer.
func (r *BrandRepository) Upsert(ctx context.Context, brand *models.Brand) error {
	return translate(r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "colors", "updated_at"}),
		Where: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: "brands.updated_at <= excluded.updated_at"},
		}},
	}).Create(brand).Error)
}

// FindMany returns the brands with the given IDs that are known.
func (r *BrandRepository) FindMany(ctx context.Context, ids []uuid.UUID) ([]models.Brand, error) {
	var brands []models.Brand
	if len(ids) == 0 {
		return brands, nil
	}
	return brands, translate(r.db.WithContext(ctx).Where("id IN ?", ids).Find(&brands).Error)
}

func (r *BrandRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.Brand{}, "id = ?", id).Error)
}

// DesignRepository reads and writes the copy of which brand each design
// belongs to.
type DesignRepository struct{ db *gorm.DB }

// Upsert stores the design's brand.
func (r *DesignRepository) Upsert(ctx context.Context, design *models.Design) error {
	return translate(r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"brand_id"}),
	}).Create(design).Error)
}

func (r *DesignRepository) Find(ctx context.Context, id uuid.UUID) (*models.Design, error) {
	var design models.Design
	if err := r.db.WithContext(ctx).First(&design, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &design, nil
}

// Delete removes the design. A missing one is not an error: the event that
// removes it may arrive twice.
func (r *DesignRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.Design{}, "id = ?", id).Error)
}

// DeleteAllForBrand removes the brand's designs.
func (r *DesignRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.Design{}, "brand_id = ?", brandID).Error)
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
