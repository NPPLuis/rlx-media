package repositories

import (
	"context"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

// ProjectRepository reads and writes video projects.
type ProjectRepository struct{ db *gorm.DB }

// ProjectFilter narrows and orders a listing of one brand's projects.
type ProjectFilter struct {
	Query string // matches the name, case-insensitive
	Sort  string // one of the keys of projectSorts
	Page
}

var projectSorts = map[string]string{
	"name":        "lower(name) ASC, id ASC",
	"-name":       "lower(name) DESC, id DESC",
	"created_at":  "created_at ASC, id ASC",
	"-created_at": "created_at DESC, id DESC",
	"updated_at":  "updated_at ASC, id ASC",
	"-updated_at": "updated_at DESC, id DESC",
	"duration":    "duration ASC, id ASC",
	"-duration":   "duration DESC, id DESC",
}

// ValidProjectSort reports whether sort is an accepted ordering.
func ValidProjectSort(sort string) bool {
	_, ok := projectSorts[sort]
	return ok
}

// listColumns leaves out the document, which can be large.
const listColumns = "id, brand_id, name, width, height, fps, duration, version, created_by, updated_by, created_at, updated_at"

func (r *ProjectRepository) Create(ctx context.Context, project *models.Project) error {
	return translate(r.db.WithContext(ctx).Create(project).Error)
}

func (r *ProjectRepository) Find(ctx context.Context, id uuid.UUID) (*models.Project, error) {
	var project models.Project
	if err := r.db.WithContext(ctx).First(&project, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &project, nil
}

// FindForUpdate loads the project and locks its row until the transaction
// ends, so concurrent saves of one project run one after the other.
func (r *ProjectRepository) FindForUpdate(ctx context.Context, id uuid.UUID) (*models.Project, error) {
	var project models.Project
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&project, "id = ?", id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &project, nil
}

// SaveIfVersion writes the project only if the stored version is still
// expected, and reports ErrStale otherwise.
func (r *ProjectRepository) SaveIfVersion(ctx context.Context, project *models.Project, expected int) error {
	res := r.db.WithContext(ctx).Model(&models.Project{}).
		Where("id = ? AND version = ?", project.ID, expected).
		Updates(map[string]any{
			"name":       project.Name,
			"width":      project.Width,
			"height":     project.Height,
			"fps":        project.FPS,
			"duration":   project.Duration,
			"document":   project.Document,
			"version":    project.Version,
			"updated_by": project.UpdatedBy,
			"updated_at": project.UpdatedAt,
		})
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrStale
	}
	return nil
}

func (r *ProjectRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Project{}, "id = ?", id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteAllForBrand removes the brand's projects and returns them, without
// their documents.
func (r *ProjectRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID) ([]models.Project, error) {
	var removed []models.Project
	err := r.db.WithContext(ctx).
		Raw("DELETE FROM projects WHERE brand_id = ? RETURNING "+listColumns, brandID).
		Scan(&removed).Error
	return removed, translate(err)
}

// List returns one page of a brand's projects, without their documents.
func (r *ProjectRepository) List(ctx context.Context, brandID uuid.UUID, f ProjectFilter) ([]models.Project, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Project{}).Where("brand_id = ?", brandID)
	if f.Query != "" {
		q = q.Where("name ILIKE ?", "%"+escapeLike(f.Query)+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := projectSorts[f.Sort]
	if !ok {
		order = projectSorts["-updated_at"]
	}
	var projects []models.Project
	err := q.Select(listColumns).Order(order).Limit(f.PerPage).Offset(f.offset()).Find(&projects).Error
	return projects, total, translate(err)
}
