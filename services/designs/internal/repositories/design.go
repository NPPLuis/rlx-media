package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
)

// DesignRepository reads and writes designs.
type DesignRepository struct{ db *gorm.DB }

// DesignFilter narrows and orders a listing of one brand's designs.
type DesignFilter struct {
	Query string // matches the name, case-insensitive
	Sort  string // one of the keys of designSorts
	Page
}

var designSorts = map[string]string{
	"name":        "lower(name) ASC, id ASC",
	"-name":       "lower(name) DESC, id DESC",
	"created_at":  "created_at ASC, id ASC",
	"-created_at": "created_at DESC, id DESC",
	"updated_at":  "updated_at ASC, id ASC",
	"-updated_at": "updated_at DESC, id DESC",
}

// ValidDesignSort reports whether sort is an accepted ordering.
func ValidDesignSort(sort string) bool {
	_, ok := designSorts[sort]
	return ok
}

// listColumns leaves out the document, which can be large.
const listColumns = "id, brand_id, name, width, height, version, template_id, created_by, updated_by, created_at, updated_at"

func (r *DesignRepository) Create(ctx context.Context, design *models.Design) error {
	return translate(r.db.WithContext(ctx).Create(design).Error)
}

func (r *DesignRepository) Find(ctx context.Context, id uuid.UUID) (*models.Design, error) {
	var design models.Design
	if err := r.db.WithContext(ctx).First(&design, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &design, nil
}

// FindForUpdate loads the design and locks its row until the transaction
// ends, so concurrent saves of one design run one after the other.
func (r *DesignRepository) FindForUpdate(ctx context.Context, id uuid.UUID) (*models.Design, error) {
	var design models.Design
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&design, "id = ?", id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &design, nil
}

// SaveIfVersion writes the design only if the stored version is still
// expected, and reports ErrStale otherwise.
func (r *DesignRepository) SaveIfVersion(ctx context.Context, design *models.Design, expected int) error {
	res := r.db.WithContext(ctx).Model(&models.Design{}).
		Where("id = ? AND version = ?", design.ID, expected).
		Updates(map[string]any{
			"name":       design.Name,
			"width":      design.Width,
			"height":     design.Height,
			"document":   design.Document,
			"version":    design.Version,
			"updated_by": design.UpdatedBy,
			"updated_at": design.UpdatedAt,
		})
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrStale
	}
	return nil
}

func (r *DesignRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Design{}, "id = ?", id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteAllForBrand removes the brand's designs and returns them, without
// their documents.
func (r *DesignRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID) ([]models.Design, error) {
	var removed []models.Design
	err := r.db.WithContext(ctx).
		Raw("DELETE FROM designs WHERE brand_id = ? RETURNING "+listColumns, brandID).
		Scan(&removed).Error
	return removed, translate(err)
}

// List returns one page of a brand's designs, without their documents.
func (r *DesignRepository) List(ctx context.Context, brandID uuid.UUID, f DesignFilter) ([]models.Design, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Design{}).Where("brand_id = ?", brandID)
	if f.Query != "" {
		q = q.Where("name ILIKE ?", "%"+escapeLike(f.Query)+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := designSorts[f.Sort]
	if !ok {
		order = designSorts["-updated_at"]
	}
	var designs []models.Design
	err := q.Select(listColumns).Order(order).Limit(f.PerPage).Offset(f.offset()).Find(&designs).Error
	return designs, total, translate(err)
}
