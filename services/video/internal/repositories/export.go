package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

// ExportRepository reads and writes the exports and the files they need.
type ExportRepository struct{ db *gorm.DB }

// ExportFilter orders a listing of one project's exports.
type ExportFilter struct {
	Sort string // one of the keys of exportSorts
	Page
}

var exportSorts = map[string]string{
	"created_at":  "created_at ASC, id ASC",
	"-created_at": "created_at DESC, id DESC",
}

// ValidExportSort reports whether sort is an accepted ordering.
func ValidExportSort(sort string) bool {
	_, ok := exportSorts[sort]
	return ok
}

// exportColumns leaves out the document, which can be large.
const exportColumns = "id, project_id, brand_id, name, width, height, fps, duration, project_version, status, progress, error, size_bytes, resource_id, created_by, created_at, started_at, finished_at"

// Create stores the export and the files it needs.
func (r *ExportRepository) Create(ctx context.Context, export *models.Export, sources []models.ExportSource) error {
	if err := r.db.WithContext(ctx).Create(export).Error; err != nil {
		return translate(err)
	}
	if len(sources) == 0 {
		return nil
	}
	return translate(r.db.WithContext(ctx).Create(&sources).Error)
}

// Find returns the export with its document.
func (r *ExportRepository) Find(ctx context.Context, id uuid.UUID) (*models.Export, error) {
	var export models.Export
	if err := r.db.WithContext(ctx).First(&export, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &export, nil
}

// FindForUpdate loads the export and locks its row until the transaction
// ends.
func (r *ExportRepository) FindForUpdate(ctx context.Context, id uuid.UUID) (*models.Export, error) {
	var export models.Export
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&export, "id = ?", id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &export, nil
}

// Unfinished reports whether the project has an export that is waiting,
// queued or rendering.
func (r *ExportRepository) Unfinished(ctx context.Context, projectID uuid.UUID) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Export{}).
		Where("project_id = ? AND status IN ?", projectID, []string{models.ExportWaiting, models.ExportQueued, models.ExportRendering}).
		Count(&n).Error
	return n > 0, translate(err)
}

// List returns one page of a project's exports, without their documents.
func (r *ExportRepository) List(ctx context.Context, projectID uuid.UUID, f ExportFilter) ([]models.Export, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Export{}).Where("project_id = ?", projectID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := exportSorts[f.Sort]
	if !ok {
		order = exportSorts["-created_at"]
	}
	var exports []models.Export
	err := q.Select(exportColumns).Order(order).Limit(f.PerPage).Offset(f.offset()).Find(&exports).Error
	return exports, total, translate(err)
}

// Sources returns the files the export needs, in ID order.
func (r *ExportRepository) Sources(ctx context.Context, exportID uuid.UUID) ([]models.ExportSource, error) {
	var sources []models.ExportSource
	err := r.db.WithContext(ctx).Where("export_id = ?", exportID).Order("resource_id").Find(&sources).Error
	return sources, translate(err)
}

// MarkReceived records that a file was handed over and returns how many are
// still missing. ErrNotFound means the export does not need that file.
func (r *ExportRepository) MarkReceived(ctx context.Context, exportID, resourceID uuid.UUID, at time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Model(&models.ExportSource{}).
		Where("export_id = ? AND resource_id = ?", exportID, resourceID).
		Update("received_at", at)
	if res.Error != nil {
		return 0, translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return 0, ErrNotFound
	}
	var missing int64
	err := r.db.WithContext(ctx).Model(&models.ExportSource{}).
		Where("export_id = ? AND received_at IS NULL", exportID).
		Count(&missing).Error
	return missing, translate(err)
}

// SetStatus moves an export from one status to another and reports
// ErrStale when it is no longer in from.
func (r *ExportRepository) SetStatus(ctx context.Context, id uuid.UUID, from, to string) error {
	res := r.db.WithContext(ctx).Model(&models.Export{}).
		Where("id = ? AND status = ?", id, from).
		Update("status", to)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrStale
	}
	return nil
}

// Claim takes the oldest queued export for a worker and marks it rendering.
// Workers skip a row another one is claiming. ErrNotFound means the queue is
// empty.
func (r *ExportRepository) Claim(ctx context.Context, at time.Time) (*models.Export, error) {
	var claimed []models.Export
	err := r.db.WithContext(ctx).Raw(`
		UPDATE exports SET status = ?, started_at = ?, progress = 0
		WHERE id = (
			SELECT id FROM exports WHERE status = ?
			ORDER BY created_at, id LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING *`, models.ExportRendering, at, models.ExportQueued).Scan(&claimed).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(claimed) == 0 {
		return nil, ErrNotFound
	}
	return &claimed[0], nil
}

// SetProgress records how far a render got. ErrStale means the export is
// not rendering any more: it was deleted.
func (r *ExportRepository) SetProgress(ctx context.Context, id uuid.UUID, progress float64) error {
	res := r.db.WithContext(ctx).Model(&models.Export{}).
		Where("id = ? AND status = ?", id, models.ExportRendering).
		Update("progress", progress)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrStale
	}
	return nil
}

// Finish ends a render as done or failed and returns the export. ErrStale
// means it is not rendering any more.
func (r *ExportRepository) Finish(ctx context.Context, id uuid.UUID, status string, size *int64, reason *string, at time.Time) (*models.Export, error) {
	// A failed export keeps the progress it reached.
	var finished []models.Export
	err := r.db.WithContext(ctx).Raw(`
		UPDATE exports SET status = ?, progress = CASE WHEN ? THEN 1 ELSE progress END,
			size_bytes = ?, error = ?, finished_at = ?
		WHERE id = ? AND status = ?
		RETURNING `+exportColumns,
		status, status == models.ExportDone, size, reason, at, id, models.ExportRendering).Scan(&finished).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(finished) == 0 {
		return nil, ErrStale
	}
	return &finished[0], nil
}

// Requeue puts every rendering export back in the queue. It runs when the
// service starts, since a render cannot outlive the process that ran it.
func (r *ExportRepository) Requeue(ctx context.Context) (int64, error) {
	res := r.db.WithContext(ctx).Model(&models.Export{}).
		Where("status = ?", models.ExportRendering).
		Updates(map[string]any{"status": models.ExportQueued, "progress": 0, "started_at": nil})
	return res.RowsAffected, translate(res.Error)
}

// FailWaiting fails the exports that have been waiting for their files since
// before the given time, and returns them.
func (r *ExportRepository) FailWaiting(ctx context.Context, before time.Time, reason string, at time.Time) ([]models.Export, error) {
	var failed []models.Export
	err := r.db.WithContext(ctx).Raw(`
		UPDATE exports SET status = ?, error = ?, finished_at = ?
		WHERE status = ? AND created_at < ?
		RETURNING `+exportColumns,
		models.ExportFailed, reason, at, models.ExportWaiting, before).Scan(&failed).Error
	return failed, translate(err)
}

// SetResource records the brands file a finished export was saved as.
// ErrStale means it already has one.
func (r *ExportRepository) SetResource(ctx context.Context, id, resourceID uuid.UUID) error {
	res := r.db.WithContext(ctx).Model(&models.Export{}).
		Where("id = ? AND resource_id IS NULL", id).
		Update("resource_id", resourceID)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrStale
	}
	return nil
}

// ForgetResource clears a deleted brands file from the exports saved as it.
func (r *ExportRepository) ForgetResource(ctx context.Context, resourceID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Model(&models.Export{}).
		Where("resource_id = ?", resourceID).
		Update("resource_id", nil).Error)
}

func (r *ExportRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Export{}, "id = ?", id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Existing returns those of ids that are exports.
func (r *ExportRepository) Existing(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	found := map[uuid.UUID]bool{}
	if len(ids) == 0 {
		return found, nil
	}
	var rows []uuid.UUID
	err := r.db.WithContext(ctx).Model(&models.Export{}).Where("id IN ?", ids).Pluck("id", &rows).Error
	if err != nil {
		return nil, translate(err)
	}
	for _, id := range rows {
		found[id] = true
	}
	return found, nil
}
