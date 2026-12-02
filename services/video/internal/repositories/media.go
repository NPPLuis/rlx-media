package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

// MediaRepository reads and writes the copy of the brands' media files.
type MediaRepository struct{ db *gorm.DB }

// MediaFilter narrows and orders a listing of one brand's usable media.
type MediaFilter struct {
	Query string // matches the name, case-insensitive
	Kind  string // video, audio, image or "" for all
	Sort  string // one of the keys of mediaSorts
	Page
}

var mediaSorts = map[string]string{
	"name":        "lower(name) ASC, resource_id ASC",
	"-name":       "lower(name) DESC, resource_id DESC",
	"added_at":    "added_at ASC, resource_id ASC",
	"-added_at":   "added_at DESC, resource_id DESC",
	"duration":    "duration_ms ASC NULLS FIRST, resource_id ASC",
	"-duration":   "duration_ms DESC NULLS LAST, resource_id DESC",
	"size_bytes":  "size_bytes ASC, resource_id ASC",
	"-size_bytes": "size_bytes DESC, resource_id DESC",
}

// ValidMediaSort reports whether sort is an accepted ordering.
func ValidMediaSort(sort string) bool {
	_, ok := mediaSorts[sort]
	return ok
}

// usable matches the files a timeline can use: videos and sound with a
// known length, and images with a known size. Files uploaded before the
// brands service probed media have neither.
const usable = `(kind = 'video' AND duration_ms IS NOT NULL AND (has_video OR has_audio))
	OR (kind = 'audio' AND duration_ms IS NOT NULL)
	OR (kind = 'image' AND width IS NOT NULL AND height IS NOT NULL)`

// Upsert stores the file as announced. A file seen before keeps the time it
// was first added.
func (r *MediaRepository) Upsert(ctx context.Context, m *models.Media) error {
	return translate(r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "resource_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"brand_id", "name", "content_type", "kind", "size_bytes", "duration_ms",
			"width", "height", "has_video", "has_audio", "has_thumbnail", "updated_at",
		}),
	}).Create(m).Error)
}

// Delete removes one file. A missing one is not an error: the event that
// removes it may arrive twice.
func (r *MediaRepository) Delete(ctx context.Context, resourceID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.Media{}, "resource_id = ?", resourceID).Error)
}

// DeleteAllForBrand removes every file of the brand.
func (r *MediaRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.Media{}, "brand_id = ?", brandID).Error)
}

// FindForBrand returns those of ids that are files of the brand, usable or
// not, keyed by ID.
func (r *MediaRepository) FindForBrand(ctx context.Context, brandID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]models.Media, error) {
	found := map[uuid.UUID]models.Media{}
	if len(ids) == 0 {
		return found, nil
	}
	var rows []models.Media
	err := r.db.WithContext(ctx).Where("brand_id = ? AND resource_id IN ?", brandID, ids).Find(&rows).Error
	if err != nil {
		return nil, translate(err)
	}
	for _, m := range rows {
		found[m.ResourceID] = m
	}
	return found, nil
}

// List returns one page of the brand's usable media and how many there are
// in all.
func (r *MediaRepository) List(ctx context.Context, brandID uuid.UUID, f MediaFilter) ([]models.Media, int64, error) {
	order, ok := mediaSorts[f.Sort]
	if !ok {
		order = mediaSorts["-added_at"]
	}
	q := r.db.WithContext(ctx).Model(&models.Media{}).Where("brand_id = ?", brandID).Where(usable)
	if f.Kind != "" {
		q = q.Where("kind = ?", f.Kind)
	}
	if f.Query != "" {
		q = q.Where("name ILIKE ?", "%"+escapeLike(f.Query)+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	var rows []models.Media
	err := q.Order(order).Limit(f.PerPage).Offset(f.offset()).Find(&rows).Error
	return rows, total, translate(err)
}
