package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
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
