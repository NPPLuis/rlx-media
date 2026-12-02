package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

// ResourceRepository reads and writes the files of a brand.
type ResourceRepository struct{ db *gorm.DB }

// ResourceRow is a resource with the uploader's name, empty when the
// account is unknown.
type ResourceRow struct {
	models.Resource `gorm:"embedded"`
	UploaderName    string
}

// ResourceFilter narrows and orders a resource listing.
type ResourceFilter struct {
	Query string // matches the file name, case-insensitive
	Sort  string // one of the keys of resourceSorts
	Page
}

var resourceSorts = map[string]string{
	"name":        "lower(r.name) ASC, r.id ASC",
	"-name":       "lower(r.name) DESC, r.id DESC",
	"created_at":  "r.created_at ASC, r.id ASC",
	"-created_at": "r.created_at DESC, r.id DESC",
	"size":        "r.size_bytes ASC, r.id ASC",
	"-size":       "r.size_bytes DESC, r.id DESC",
}

// ValidResourceSort reports whether sort is an accepted ordering.
func ValidResourceSort(sort string) bool {
	_, ok := resourceSorts[sort]
	return ok
}

func (r *ResourceRepository) Create(ctx context.Context, resource *models.Resource) error {
	return translate(r.db.WithContext(ctx).Create(resource).Error)
}

// Find returns a resource of the brand.
func (r *ResourceRepository) Find(ctx context.Context, brandID, id uuid.UUID) (*models.Resource, error) {
	var resource models.Resource
	err := r.db.WithContext(ctx).First(&resource, "brand_id = ? AND id = ?", brandID, id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &resource, nil
}

// FindRow returns a resource of the brand with the uploader's name.
func (r *ResourceRepository) FindRow(ctx context.Context, brandID, id uuid.UUID) (*ResourceRow, error) {
	var rows []ResourceRow
	err := r.rows(ctx).Where("r.brand_id = ? AND r.id = ?", brandID, id).Limit(1).Scan(&rows).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

func (r *ResourceRepository) Delete(ctx context.Context, brandID, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Resource{}, "brand_id = ? AND id = ?", brandID, id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns one page of a brand's resources and the total matching.
func (r *ResourceRepository) List(ctx context.Context, brandID uuid.UUID, f ResourceFilter) ([]ResourceRow, int64, error) {
	base := func() *gorm.DB {
		q := r.db.WithContext(ctx).Table("resources AS r").Where("r.brand_id = ?", brandID)
		if f.Query != "" {
			q = q.Where("r.name ILIKE ?", "%"+escapeLike(f.Query)+"%")
		}
		return q
	}
	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := resourceSorts[f.Sort]
	if !ok {
		order = resourceSorts["-created_at"]
	}
	var rows []ResourceRow
	err := base().
		Select("r.*, coalesce(u.name, '') AS uploader_name").
		Joins("LEFT JOIN users u ON u.id = r.uploaded_by").
		Order(order).Limit(f.PerPage).Offset(f.offset()).
		Scan(&rows).Error
	return rows, total, translate(err)
}

// StorageKeys returns the file keys of every resource of the brands.
func (r *ResourceRepository) StorageKeys(ctx context.Context, brandIDs ...uuid.UUID) ([]string, error) {
	if len(brandIDs) == 0 {
		return nil, nil
	}
	var keys []string
	err := r.db.WithContext(ctx).Model(&models.Resource{}).
		Where("brand_id IN ?", brandIDs).
		Pluck("storage_key", &keys).Error
	return keys, translate(err)
}

func (r *ResourceRepository) rows(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Table("resources AS r").
		Select("r.*, coalesce(u.name, '') AS uploader_name").
		Joins("LEFT JOIN users u ON u.id = r.uploaded_by")
}
