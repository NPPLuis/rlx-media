package repositories

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

// BrandRepository reads and writes brands.
type BrandRepository struct{ db *gorm.DB }

// BrandRow is a brand with the caller's role and its counters.
type BrandRow struct {
	models.Brand      `gorm:"embedded"`
	Role              string // the caller's role; empty when not a member
	ResourceCount     int64
	CollaboratorCount int64
	StorageBytes      int64
}

// BrandFilter narrows and orders a brand listing.
type BrandFilter struct {
	Query string // matches the name, case-insensitive
	Sort  string // one of the keys of brandSorts
	Page
}

var brandSorts = map[string]string{
	"name":        "lower(b.name) ASC, b.id ASC",
	"-name":       "lower(b.name) DESC, b.id DESC",
	"created_at":  "b.created_at ASC, b.id ASC",
	"-created_at": "b.created_at DESC, b.id DESC",
	"updated_at":  "b.updated_at ASC, b.id ASC",
	"-updated_at": "b.updated_at DESC, b.id DESC",
}

// ValidBrandSort reports whether sort is an accepted ordering.
func ValidBrandSort(sort string) bool {
	_, ok := brandSorts[sort]
	return ok
}

const brandRowColumns = `b.*,
	(SELECT count(*) FROM resources r WHERE r.brand_id = b.id) AS resource_count,
	(SELECT coalesce(sum(r.size_bytes), 0) FROM resources r WHERE r.brand_id = b.id) AS storage_bytes,
	(SELECT count(*) FROM brand_members bm WHERE bm.brand_id = b.id) AS collaborator_count`

func (r *BrandRepository) Create(ctx context.Context, brand *models.Brand) error {
	return translate(r.db.WithContext(ctx).Create(brand).Error)
}

func (r *BrandRepository) Save(ctx context.Context, brand *models.Brand) error {
	return translate(r.db.WithContext(ctx).Save(brand).Error)
}

// FindForUpdate loads a brand and locks it for the current transaction, so
// concurrent changes to the same brand apply one after the other.
func (r *BrandRepository) FindForUpdate(ctx context.Context, id uuid.UUID) (*models.Brand, error) {
	var brand models.Brand
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&brand, "id = ?", id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &brand, nil
}

// FindRow returns the brand with userID's role on it.
func (r *BrandRepository) FindRow(ctx context.Context, id, userID uuid.UUID) (*BrandRow, error) {
	var rows []BrandRow
	err := r.db.WithContext(ctx).Table("brands AS b").
		Select(brandRowColumns+", coalesce(m.role, '') AS role").
		Joins("LEFT JOIN brand_members m ON m.brand_id = b.id AND m.user_id = ?", userID).
		Where("b.id = ?", id).
		Limit(1).
		Scan(&rows).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}
	return &rows[0], nil
}

// ListForMember returns one page of the brands userID belongs to and the
// total number matching the filter.
func (r *BrandRepository) ListForMember(ctx context.Context, userID uuid.UUID, f BrandFilter) ([]BrandRow, int64, error) {
	base := func() *gorm.DB {
		q := r.db.WithContext(ctx).Table("brands AS b").
			Joins("JOIN brand_members m ON m.brand_id = b.id AND m.user_id = ?", userID)
		if f.Query != "" {
			q = q.Where("b.name ILIKE ?", "%"+escapeLike(f.Query)+"%")
		}
		return q
	}

	var total int64
	if err := base().Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := brandSorts[f.Sort]
	if !ok {
		order = brandSorts["-updated_at"]
	}
	var rows []BrandRow
	err := base().Select(brandRowColumns + ", m.role AS role").
		Order(order).Limit(f.PerPage).Offset(f.offset()).
		Scan(&rows).Error
	return rows, total, translate(err)
}

// ListOwnedBy returns every brand userID owns.
func (r *BrandRepository) ListOwnedBy(ctx context.Context, userID uuid.UUID) ([]models.Brand, error) {
	var brands []models.Brand
	err := r.db.WithContext(ctx).Where("owner_id = ?", userID).Find(&brands).Error
	return brands, translate(err)
}

// Delete removes the brand; its members and resources go with it.
func (r *BrandRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Brand{}, "id = ?", id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Stats are the totals over the brands one user belongs to.
type Stats struct {
	Brands        int64
	Resources     int64
	StorageBytes  int64
	Collaborators int64
}

// StatsForMember counts the brands of userID, their files and the distinct
// other people on them.
func (r *BrandRepository) StatsForMember(ctx context.Context, userID uuid.UUID) (*Stats, error) {
	var stats Stats
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			(SELECT count(*) FROM brand_members WHERE user_id = @user) AS brands,
			(SELECT count(*) FROM resources r
				JOIN brand_members m ON m.brand_id = r.brand_id AND m.user_id = @user) AS resources,
			(SELECT coalesce(sum(r.size_bytes), 0) FROM resources r
				JOIN brand_members m ON m.brand_id = r.brand_id AND m.user_id = @user) AS storage_bytes,
			(SELECT count(DISTINCT o.user_id) FROM brand_members o
				JOIN brand_members m ON m.brand_id = o.brand_id AND m.user_id = @user
				WHERE o.user_id <> @user) AS collaborators`,
		sql.Named("user", userID)).
		Scan(&stats).Error
	return &stats, translate(err)
}
