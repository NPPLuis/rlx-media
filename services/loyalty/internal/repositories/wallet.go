package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// maxShownAttempts is how often a job may fail for a passing reason before
// Problems tells about it.
const maxShownAttempts = 5

// WalletJobRepository reads and writes what the wallets still have to be told.
type WalletJobRepository struct{ db *gorm.DB }

// join is what happens to a job that is already there when it is added again:
// it gets the newer change, runs when the first of the two would, and starts
// over after a failure.
var join = clause.OnConflict{
	Columns: []clause.Column{{Name: "kind"}, {Name: "target_id"}},
	DoUpdates: clause.Assignments(map[string]any{
		"revision":  gorm.Expr("wallet_jobs.revision + 1"),
		"notify":    gorm.Expr("wallet_jobs.notify OR excluded.notify"),
		"run_after": gorm.Expr("LEAST(wallet_jobs.run_after, excluded.run_after)"),
		"attempts":  0,
		"failed_at": nil,
	}),
}

// Add adds jobs, each to the one that waits for the same target, if any.
func (r *WalletJobRepository) Add(ctx context.Context, jobs ...models.WalletJob) error {
	if len(jobs) == 0 {
		return nil
	}
	for i := range jobs {
		jobs[i].Revision = 1
	}
	return translate(r.db.WithContext(ctx).Clauses(join).CreateInBatches(jobs, 500).Error)
}

// inWallet picks the cards that are in the wallet of a kind of job.
var inWallet = map[string]string{
	models.JobGoogleObject: "google_saved",
	models.JobApplePush:    "EXISTS (SELECT 1 FROM apple_registrations a WHERE a.card_id = cards.id)",
}

// AddForCards adds a job of the kind, google_object or apple_push, for every
// card of the program that is in that wallet, perSecond of them each second
// from the given time on. A new design then does not hold up the cards that
// are being stamped.
func (r *WalletJobRepository) AddForCards(ctx context.Context, kind string, programID uuid.UUID, from time.Time, perSecond int) error {
	return translate(r.db.WithContext(ctx).Exec(`
		INSERT INTO wallet_jobs (kind, target_id, revision, run_after)
		SELECT ?, id, 1, ?::timestamptz + (row_number() OVER (ORDER BY updated_at DESC, id) - 1) / ? * interval '1 second'
		FROM cards WHERE program_id = ? AND deleted_at IS NULL AND `+inWallet[kind]+`
		ON CONFLICT (kind, target_id) DO UPDATE SET
			revision = wallet_jobs.revision + 1, run_after = LEAST(wallet_jobs.run_after, excluded.run_after),
			attempts = 0, failed_at = NULL`,
		kind, from, perSecond, programID).Error)
}

// Claim takes the job that has waited longest for a worker, until the given
// time. Workers skip a job another one is taking. ErrNotFound means that
// nothing is due.
func (r *WalletJobRepository) Claim(ctx context.Context, kinds []string, now, until time.Time) (*models.WalletJob, error) {
	var claimed []models.WalletJob
	err := r.db.WithContext(ctx).Raw(`
		WITH next AS (
			SELECT kind, target_id, notify FROM wallet_jobs
			WHERE kind IN ? AND failed_at IS NULL AND run_after <= ? AND (locked_until IS NULL OR locked_until <= ?)
			ORDER BY run_after, kind LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		UPDATE wallet_jobs j SET locked_until = ?, attempts = j.attempts + 1, notify = false
		FROM next WHERE j.kind = next.kind AND j.target_id = next.target_id
		RETURNING j.kind, j.target_id, j.revision, next.notify, j.attempts, j.run_after, j.last_error`,
		kinds, now, now, until).Scan(&claimed).Error
	if err != nil {
		return nil, translate(err)
	}
	if len(claimed) == 0 {
		return nil, ErrNotFound
	}
	return &claimed[0], nil
}

// Finish ends a job that was carried out. When something changed since it was
// taken, it stays to be done again.
func (r *WalletJobRepository) Finish(ctx context.Context, job *models.WalletJob) error {
	res := r.db.WithContext(ctx).Delete(&models.WalletJob{}, "kind = ? AND target_id = ? AND revision = ?", job.Kind, job.TargetID, job.Revision)
	if res.Error != nil || res.RowsAffected > 0 {
		return translate(res.Error)
	}
	return r.update(ctx, job, map[string]any{"locked_until": nil, "attempts": 0, "last_error": nil})
}

// Retry gives a job back to be tried again at the given time.
func (r *WalletJobRepository) Retry(ctx context.Context, job *models.WalletJob, at time.Time, reason string) error {
	return r.update(ctx, job, map[string]any{
		"locked_until": nil, "run_after": at, "last_error": reason, "notify": gorm.Expr("notify OR ?", job.Notify),
	})
}

// Fail puts a job aside that the wallet refused for good. When something
// changed since it was taken, it is tried again instead.
func (r *WalletJobRepository) Fail(ctx context.Context, job *models.WalletJob, at time.Time, reason string) error {
	return r.update(ctx, job, map[string]any{
		"locked_until": nil, "last_error": reason, "notify": gorm.Expr("notify OR ?", job.Notify),
		"failed_at": gorm.Expr("CASE WHEN revision = ? THEN ?::timestamptz END", job.Revision, at),
	})
}

func (r *WalletJobRepository) update(ctx context.Context, job *models.WalletJob, columns map[string]any) error {
	return translate(r.db.WithContext(ctx).Model(&models.WalletJob{}).
		Where("kind = ? AND target_id = ?", job.Kind, job.TargetID).Updates(columns).Error)
}

// Revive lets the jobs of the given kinds that were put aside run again, and
// returns how many there were.
func (r *WalletJobRepository) Revive(ctx context.Context, kinds []string, now time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Model(&models.WalletJob{}).
		Where("kind IN ? AND failed_at IS NOT NULL", kinds).
		Updates(map[string]any{"failed_at": nil, "attempts": 0, "run_after": now})
	return res.RowsAffected, translate(res.Error)
}

// Problems returns why jobs of a program and its cards do not get through,
// for each kind that has any.
func (r *WalletJobRepository) Problems(ctx context.Context, programID uuid.UUID) ([]models.WalletProblem, error) {
	var problems []models.WalletProblem
	err := r.db.WithContext(ctx).Raw(`
		SELECT kind, count(*) AS jobs, max(last_error) AS error FROM wallet_jobs
		WHERE last_error IS NOT NULL AND (failed_at IS NOT NULL OR attempts >= ?)
			AND (target_id = ? OR target_id IN (SELECT id FROM cards WHERE program_id = ?))
		GROUP BY kind ORDER BY kind`, maxShownAttempts, programID, programID).Scan(&problems).Error
	return problems, translate(err)
}
