package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// ProgramRepository reads and writes programs. A program
// that is deleted, or whose brand is, is closed: it stays in the table for a while, and every method that
// finds a program leaves it out.
type ProgramRepository struct{ db *gorm.DB }

// Create inserts the program, or reports ErrDuplicate when the brand has one
// already or the slug is taken. The transaction can go on after either.
func (r *ProgramRepository) Create(ctx context.Context, program *models.Program) error {
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(program)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrDuplicate
	}
	return nil
}

func (r *ProgramRepository) FindByBrand(ctx context.Context, brandID uuid.UUID) (*models.Program, error) {
	return r.find(ctx, nil, "brand_id = ?", brandID)
}

// FindByBrandForUpdate locks the program for a change of its settings.
func (r *ProgramRepository) FindByBrandForUpdate(ctx context.Context, brandID uuid.UUID) (*models.Program, error) {
	return r.find(ctx, &forUpdate, "brand_id = ?", brandID)
}

// FindByBrandForShare keeps the program's settings as they are until the
// transaction ends.
func (r *ProgramRepository) FindByBrandForShare(ctx context.Context, brandID uuid.UUID) (*models.Program, error) {
	return r.find(ctx, &forShare, "brand_id = ?", brandID)
}

// FindAny finds a program by its ID, also one that is closed, for the wallets.
func (r *ProgramRepository) FindAny(ctx context.Context, id uuid.UUID) (*models.Program, error) {
	var program models.Program
	if err := r.db.WithContext(ctx).First(&program, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &program, nil
}

func (r *ProgramRepository) FindBySlug(ctx context.Context, slug string) (*models.Program, error) {
	return r.find(ctx, nil, "slug = ?", slug)
}

// FindBySlugForShare is FindBySlug with the lock of FindByBrandForShare.
func (r *ProgramRepository) FindBySlugForShare(ctx context.Context, slug string) (*models.Program, error) {
	return r.find(ctx, &forShare, "slug = ?", slug)
}

func (r *ProgramRepository) find(ctx context.Context, lock *clause.Locking, where string, arg any) (*models.Program, error) {
	q := r.db.WithContext(ctx)
	if lock != nil {
		q = q.Clauses(*lock)
	}
	var program models.Program
	if err := q.Where("closed_at IS NULL").First(&program, where, arg).Error; err != nil {
		return nil, translate(err)
	}
	return &program, nil
}

// SaveIfVersion writes the program's settings only if the stored version is
// still expected, and reports ErrStale otherwise.
func (r *ProgramRepository) SaveIfVersion(ctx context.Context, program *models.Program, expected int) error {
	res := r.db.WithContext(ctx).Model(&models.Program{}).
		Where("id = ? AND version = ?", program.ID, expected).
		Updates(map[string]any{
			"status":          program.Status,
			"name":            program.Name,
			"display_name":    program.DisplayName,
			"reward":          program.Reward,
			"stamps_required": program.StampsRequired,
			"daily_limit":     program.DailyLimit,
			"timezone":        program.Timezone,
			"locale":          program.Locale,
			"style":           program.Style,
			"texts":           program.Texts,
			"logo_key":        program.LogoKey,
			"stamp_key":       program.StampKey,
			"empty_key":       program.EmptyKey,
			"background_key":  program.BackgroundKey,

			"background_design_id":      program.BackgroundDesignID,
			"background_design_version": program.BackgroundDesignVersion,

			"design_version": program.DesignVersion,
			"version":        program.Version,
			"updated_at":     program.UpdatedAt,
		})
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrStale
	}
	return nil
}

// Touch records that the program's cards look different at the given time
// though none of its own settings changed, as when its brand gets a new name.
func (r *ProgramRepository) Touch(ctx context.Context, id uuid.UUID, at time.Time) error {
	return translate(r.db.WithContext(ctx).Model(&models.Program{}).Where("id = ?", id).UpdateColumn("updated_at", at).Error)
}

// Close closes the brand's program, if it has one.
func (r *ProgramRepository) Close(ctx context.Context, brandID uuid.UUID, at time.Time) error {
	return translate(r.db.WithContext(ctx).Model(&models.Program{}).
		Where("brand_id = ? AND closed_at IS NULL", brandID).
		UpdateColumn("closed_at", at).Error)
}

// Purge removes the programs closed before the given time, with their cards,
// and returns what they were.
func (r *ProgramRepository) Purge(ctx context.Context, before time.Time) ([]models.Program, error) {
	var gone []models.Program
	err := r.db.WithContext(ctx).Clauses(clause.Returning{}).Delete(&gone, "closed_at < ?", before).Error
	return gone, translate(err)
}

// Stats counts what happened on the program's cards. Deleted cards are left
// out.
func (r *ProgramRepository) Stats(ctx context.Context, programID uuid.UUID) (*models.ProgramStats, error) {
	var stats models.ProgramStats
	err := r.db.WithContext(ctx).Raw(`
		WITH live AS (
			SELECT id, stamps FROM cards WHERE program_id = ? AND deleted_at IS NULL
		)
		SELECT
			(SELECT count(*) FROM live) AS cards,
			(SELECT count(*) FROM live WHERE stamps > 0) AS cards_in_round,
			(SELECT coalesce(sum(e.count), 0) FROM card_events e JOIN live ON live.id = e.card_id
				WHERE e.type = 'stamp' AND e.undone_at IS NULL) AS stamps,
			(SELECT count(*) FROM card_rewards w JOIN live ON live.id = w.card_id) AS rewards_earned,
			(SELECT count(*) FROM card_rewards w JOIN live ON live.id = w.card_id
				WHERE w.claimed_event_id IS NOT NULL) AS rewards_claimed`, programID).
		Scan(&stats).Error
	if err != nil {
		return nil, translate(err)
	}
	return &stats, nil
}
