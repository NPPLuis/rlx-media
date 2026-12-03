package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
)

// VersionRepository reads and writes the earlier states of designs.
type VersionRepository struct{ db *gorm.DB }

// versionListColumns leaves out the document, which can be large.
const versionListColumns = "id, design_id, version, width, height, saved_by, restored_from, created_at, saved_at"

// versionOrder puts the newest state first. It is fixed: a history reads
// one way.
const versionOrder = "saved_at DESC, id DESC"

func (r *VersionRepository) Create(ctx context.Context, v *models.DesignVersion) error {
	return translate(r.db.WithContext(ctx).Create(v).Error)
}

// Overwrite replaces the state a version holds and its last save time.
func (r *VersionRepository) Overwrite(ctx context.Context, v *models.DesignVersion) error {
	res := r.db.WithContext(ctx).Model(&models.DesignVersion{}).
		Where("id = ?", v.ID).
		Updates(map[string]any{
			"version":  v.Version,
			"width":    v.Width,
			"height":   v.Height,
			"document": v.Document,
			"saved_at": v.SavedAt,
		})
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Latest returns the newest version of a design without its document, or
// ErrNotFound when the design has none.
func (r *VersionRepository) Latest(ctx context.Context, designID uuid.UUID) (*models.DesignVersion, error) {
	var v models.DesignVersion
	err := r.db.WithContext(ctx).Select(versionListColumns).
		Where("design_id = ?", designID).Order(versionOrder).
		First(&v).Error
	if err != nil {
		return nil, translate(err)
	}
	return &v, nil
}

// Find returns one version of a design with its document.
func (r *VersionRepository) Find(ctx context.Context, designID, id uuid.UUID) (*models.DesignVersion, error) {
	var v models.DesignVersion
	if err := r.db.WithContext(ctx).First(&v, "id = ? AND design_id = ?", id, designID).Error; err != nil {
		return nil, translate(err)
	}
	return &v, nil
}

// List returns one page of a design's versions, newest first, without their
// documents.
func (r *VersionRepository) List(ctx context.Context, designID uuid.UUID, p Page) ([]models.DesignVersion, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.DesignVersion{}).Where("design_id = ?", designID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	var versions []models.DesignVersion
	err := q.Select(versionListColumns).Order(versionOrder).Limit(p.PerPage).Offset(p.offset()).Find(&versions).Error
	return versions, total, translate(err)
}

// Prune deletes all but the newest keep versions of a design.
func (r *VersionRepository) Prune(ctx context.Context, designID uuid.UUID, keep int) error {
	err := r.db.WithContext(ctx).Exec(`
		DELETE FROM design_versions
		WHERE design_id = ? AND id NOT IN (
			SELECT id FROM design_versions WHERE design_id = ?
			ORDER BY `+versionOrder+` LIMIT ?
		)`, designID, designID, keep).Error
	return translate(err)
}
