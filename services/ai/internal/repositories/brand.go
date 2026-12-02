package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// BrandRepository reads and writes the copy of the brands.
type BrandRepository struct{ db *gorm.DB }

// Find returns the brand.
func (r *BrandRepository) Find(ctx context.Context, id uuid.UUID) (*models.Brand, error) {
	var brand models.Brand
	if err := r.db.WithContext(ctx).First(&brand, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &brand, nil
}

// Upsert stores the brand as announced.
func (r *BrandRepository) Upsert(ctx context.Context, brand *models.Brand) error {
	return translate(r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "short_description", "colors", "updated_at"}),
	}).Create(brand).Error)
}

// Delete removes the brand. A missing one is not an error: the event that
// removes it may arrive twice.
func (r *BrandRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.Brand{}, "id = ?", id).Error)
}
