package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// MemberRepository reads and writes the copy of the brand memberships.
type MemberRepository struct{ db *gorm.DB }

// Role returns the user's role on the brand, or "" when they are not a
// member.
func (r *MemberRepository) Role(ctx context.Context, brandID, userID uuid.UUID) (string, error) {
	var roles []string
	err := r.db.WithContext(ctx).Model(&models.BrandMember{}).
		Where("brand_id = ? AND user_id = ?", brandID, userID).
		Limit(1).Pluck("role", &roles).Error
	if err != nil || len(roles) == 0 {
		return "", translate(err)
	}
	return roles[0], nil
}

// BrandKnown reports whether the brand has any member. Every live brand has
// its owner, so an unknown brand has none.
func (r *MemberRepository) BrandKnown(ctx context.Context, brandID uuid.UUID) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.BrandMember{}).Where("brand_id = ?", brandID).Limit(1).Count(&count).Error
	return count > 0, translate(err)
}

// Upsert sets the user's role on the brand.
func (r *MemberRepository) Upsert(ctx context.Context, member *models.BrandMember) error {
	return translate(r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "brand_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"role"}),
	}).Create(member).Error)
}

// Delete removes one membership. A missing one is not an error: the event
// that removes it may arrive twice.
func (r *MemberRepository) Delete(ctx context.Context, brandID, userID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.BrandMember{}, "brand_id = ? AND user_id = ?", brandID, userID).Error)
}

// DeleteAllForBrand removes every membership of the brand.
func (r *MemberRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.BrandMember{}, "brand_id = ?", brandID).Error)
}

// BrandRepository reads and writes the copy of the brands' names.
type BrandRepository struct{ db *gorm.DB }

// Upsert stores the brand unless the stored copy is newer, so an event that
// arrives late cannot undo a later change.
func (r *BrandRepository) Upsert(ctx context.Context, brand *models.Brand) error {
	return translate(r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "updated_at"}),
		Where: clause.Where{Exprs: []clause.Expression{
			clause.Expr{SQL: "brands.updated_at <= excluded.updated_at"},
		}},
	}).Create(brand).Error)
}

func (r *BrandRepository) Find(ctx context.Context, id uuid.UUID) (*models.Brand, error) {
	return firstBrand(r.db.WithContext(ctx), id)
}

// FindForShare is Find with the brand kept from being changed or deleted
// until the transaction ends.
func (r *BrandRepository) FindForShare(ctx context.Context, id uuid.UUID) (*models.Brand, error) {
	return firstBrand(r.db.WithContext(ctx).Clauses(forShare), id)
}

func firstBrand(q *gorm.DB, id uuid.UUID) (*models.Brand, error) {
	var brand models.Brand
	if err := q.First(&brand, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &brand, nil
}

func (r *BrandRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.Brand{}, "id = ?", id).Error)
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
