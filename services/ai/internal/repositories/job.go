package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
)

// JobRepository reads and writes the generation jobs.
type JobRepository struct{ db *gorm.DB }

// JobFilter narrows and orders a listing of one brand's jobs.
type JobFilter struct {
	Kind   string // empty for every kind
	Status string // empty for every status
	Sort   string // one of the keys of jobSorts
	Page
}

var jobSorts = map[string]string{
	"created_at":  "created_at ASC, id ASC",
	"-created_at": "created_at DESC, id DESC",
}

// ValidJobSort reports whether sort is an accepted ordering.
func ValidJobSort(sort string) bool {
	_, ok := jobSorts[sort]
	return ok
}

func (r *JobRepository) Create(ctx context.Context, job *models.Job) error {
	return translate(r.db.WithContext(ctx).Create(job).Error)
}

func (r *JobRepository) Find(ctx context.Context, id uuid.UUID) (*models.Job, error) {
	var job models.Job
	if err := r.db.WithContext(ctx).First(&job, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &job, nil
}

// FindForUpdate loads the job and locks its row until the transaction ends.
func (r *JobRepository) FindForUpdate(ctx context.Context, id uuid.UUID) (*models.Job, error) {
	var job models.Job
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&job, "id = ?", id).Error
	if err != nil {
		return nil, translate(err)
	}
	return &job, nil
}

// List returns one page of a brand's jobs.
func (r *JobRepository) List(ctx context.Context, brandID uuid.UUID, f JobFilter) ([]models.Job, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Job{}).Where("brand_id = ?", brandID)
	if f.Kind != "" {
		q = q.Where("kind = ?", f.Kind)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := jobSorts[f.Sort]
	if !ok {
		order = jobSorts["-created_at"]
	}
	var jobs []models.Job
	err := q.Order(order).Limit(f.PerPage).Offset(f.offset()).Find(&jobs).Error
	return jobs, total, translate(err)
}

// Claim takes the oldest queued job for a worker and marks it running.
// Workers skip a row another one is claiming. ErrNotFound means the queue is
// empty.
func (r *JobRepository) Claim(ctx context.Context, at time.Time) (*models.Job, error) {
	var claimed []models.Job
	err := r.db.WithContext(ctx).Raw(`
		UPDATE jobs SET status = ?, started_at = ?, progress = 0
		WHERE id = (
			SELECT id FROM jobs WHERE status = ?
			ORDER BY created_at, id LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING *`, models.JobRunning, at, models.JobQueued).Scan(&claimed).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(claimed) == 0 {
		return nil, ErrNotFound
	}
	return &claimed[0], nil
}

// SetProgress records how far a provider got. ErrStale means the job is not
// running any more: it was deleted.
func (r *JobRepository) SetProgress(ctx context.Context, id uuid.UUID, progress float64) error {
	res := r.db.WithContext(ctx).Model(&models.Job{}).
		Where("id = ? AND status = ?", id, models.JobRunning).
		Update("progress", progress)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrStale
	}
	return nil
}

// Running reports whether the job is still running, which it is not once
// it was deleted.
func (r *JobRepository) Running(ctx context.Context, id uuid.UUID) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Job{}).Where("id = ? AND status = ?", id, models.JobRunning).Count(&n).Error
	return n > 0, translate(err)
}

// Finish ends a running job as done or failed and returns it. ErrStale means
// it is not running any more.
func (r *JobRepository) Finish(ctx context.Context, id uuid.UUID, status string, contentType *string, size *int64, reason *string, at time.Time) (*models.Job, error) {
	// A failed job keeps the progress it reached.
	var finished []models.Job
	err := r.db.WithContext(ctx).Raw(`
		UPDATE jobs SET status = ?, progress = CASE WHEN ? THEN 1 ELSE progress END,
			content_type = ?, size_bytes = ?, error = ?, finished_at = ?
		WHERE id = ? AND status = ?
		RETURNING *`,
		status, status == models.JobDone, contentType, size, reason, at, id, models.JobRunning).Scan(&finished).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(finished) == 0 {
		return nil, ErrStale
	}
	return &finished[0], nil
}

// FailRunning fails every running job and returns them. It runs when the
// service starts, since a generation cannot outlive the process that asked
// for it.
func (r *JobRepository) FailRunning(ctx context.Context, reason string, at time.Time) ([]models.Job, error) {
	var failed []models.Job
	err := r.db.WithContext(ctx).Raw(`
		UPDATE jobs SET status = ?, error = ?, finished_at = ?
		WHERE status = ?
		RETURNING *`, models.JobFailed, reason, at, models.JobRunning).Scan(&failed).Error
	return failed, translate(err)
}

// SetResource records the brands file a finished job was saved as. ErrStale
// means it already has one.
func (r *JobRepository) SetResource(ctx context.Context, id, resourceID uuid.UUID) error {
	res := r.db.WithContext(ctx).Model(&models.Job{}).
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

// ForgetResource clears a deleted brands file from the jobs saved as it.
func (r *JobRepository) ForgetResource(ctx context.Context, resourceID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Model(&models.Job{}).
		Where("resource_id = ?", resourceID).
		Update("resource_id", nil).Error)
}

func (r *JobRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Job{}, "id = ?", id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteAllForBrand removes every job of the brand and returns them.
func (r *JobRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID) ([]models.Job, error) {
	var removed []models.Job
	err := r.db.WithContext(ctx).Raw("DELETE FROM jobs WHERE brand_id = ? RETURNING *", brandID).Scan(&removed).Error
	return removed, translate(err)
}

// Existing returns those of ids that are jobs.
func (r *JobRepository) Existing(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	found := map[uuid.UUID]bool{}
	if len(ids) == 0 {
		return found, nil
	}
	var rows []uuid.UUID
	err := r.db.WithContext(ctx).Model(&models.Job{}).Where("id IN ?", ids).Pluck("id", &rows).Error
	if err != nil {
		return nil, translate(err)
	}
	for _, id := range rows {
		found[id] = true
	}
	return found, nil
}

// Queue moves a subtitle job whose file arrived from waiting to queued and
// returns it. ErrStale means it is not waiting any more.
func (r *JobRepository) Queue(ctx context.Context, id uuid.UUID) (*models.Job, error) {
	var queued []models.Job
	err := r.db.WithContext(ctx).Raw(`
		UPDATE jobs SET status = ? WHERE id = ? AND status = ?
		RETURNING *`, models.JobQueued, id, models.JobWaiting).Scan(&queued).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(queued) == 0 {
		return nil, ErrStale
	}
	return &queued[0], nil
}

// FailWaiting fails the jobs that have waited for their file since before
// the given time and returns them.
func (r *JobRepository) FailWaiting(ctx context.Context, before time.Time, reason string, at time.Time) ([]models.Job, error) {
	var failed []models.Job
	err := r.db.WithContext(ctx).Raw(`
		UPDATE jobs SET status = ?, error = ?, finished_at = ?
		WHERE status = ? AND created_at < ?
		RETURNING *`, models.JobFailed, reason, at, models.JobWaiting, before).Scan(&failed).Error
	return failed, translate(err)
}

// Unfinished returns those of ids that are jobs not yet done or failed:
// those whose handed-over file is still needed.
func (r *JobRepository) Unfinished(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	found := map[uuid.UUID]bool{}
	if len(ids) == 0 {
		return found, nil
	}
	var rows []uuid.UUID
	err := r.db.WithContext(ctx).Model(&models.Job{}).
		Where("id IN ? AND status IN ?", ids, []string{models.JobWaiting, models.JobQueued, models.JobRunning}).
		Pluck("id", &rows).Error
	if err != nil {
		return nil, translate(err)
	}
	for _, id := range rows {
		found[id] = true
	}
	return found, nil
}
