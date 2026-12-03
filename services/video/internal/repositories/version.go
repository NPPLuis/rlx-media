package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

// VersionRepository reads and writes the earlier states of projects.
type VersionRepository struct{ db *gorm.DB }

// versionListColumns leaves out the document, which can be large.
const versionListColumns = "id, project_id, version, width, height, fps, duration, saved_by, restored_from, created_at, saved_at"

// versionOrder puts the newest state first. It is fixed: a history reads
// one way.
const versionOrder = "saved_at DESC, id DESC"

func (r *VersionRepository) Create(ctx context.Context, v *models.ProjectVersion) error {
	return translate(r.db.WithContext(ctx).Create(v).Error)
}

// Overwrite replaces the state a version holds and its last save time.
func (r *VersionRepository) Overwrite(ctx context.Context, v *models.ProjectVersion) error {
	res := r.db.WithContext(ctx).Model(&models.ProjectVersion{}).
		Where("id = ?", v.ID).
		Updates(map[string]any{
			"version":  v.Version,
			"width":    v.Width,
			"height":   v.Height,
			"fps":      v.FPS,
			"duration": v.Duration,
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

// Latest returns the newest version of a project without its document, or
// ErrNotFound when the project has none.
func (r *VersionRepository) Latest(ctx context.Context, projectID uuid.UUID) (*models.ProjectVersion, error) {
	var v models.ProjectVersion
	err := r.db.WithContext(ctx).Select(versionListColumns).
		Where("project_id = ?", projectID).Order(versionOrder).
		First(&v).Error
	if err != nil {
		return nil, translate(err)
	}
	return &v, nil
}

// Find returns one version of a project with its document.
func (r *VersionRepository) Find(ctx context.Context, projectID, id uuid.UUID) (*models.ProjectVersion, error) {
	var v models.ProjectVersion
	if err := r.db.WithContext(ctx).First(&v, "id = ? AND project_id = ?", id, projectID).Error; err != nil {
		return nil, translate(err)
	}
	return &v, nil
}

// List returns one page of a project's versions, newest first, without
// their documents.
func (r *VersionRepository) List(ctx context.Context, projectID uuid.UUID, p Page) ([]models.ProjectVersion, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.ProjectVersion{}).Where("project_id = ?", projectID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	var versions []models.ProjectVersion
	err := q.Select(versionListColumns).Order(versionOrder).Limit(p.PerPage).Offset(p.offset()).Find(&versions).Error
	return versions, total, translate(err)
}

// Prune deletes all but the newest keep versions of a project.
func (r *VersionRepository) Prune(ctx context.Context, projectID uuid.UUID, keep int) error {
	err := r.db.WithContext(ctx).Exec(`
		DELETE FROM project_versions
		WHERE project_id = ? AND id NOT IN (
			SELECT id FROM project_versions WHERE project_id = ?
			ORDER BY `+versionOrder+` LIMIT ?
		)`, projectID, projectID, keep).Error
	return translate(err)
}
