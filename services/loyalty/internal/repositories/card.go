package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// CardRepository reads and writes cards. A deleted card stays in the table
// for a while without its first name, and every method that finds or lists
// cards leaves it out.
type CardRepository struct{ db *gorm.DB }

// CardFilter narrows and orders a listing of one brand's cards.
type CardFilter struct {
	Name string // matches anywhere in the first name, case-insensitive
	Code string // matches the start of the code
	Sort string // one of the keys of cardSorts
	Page
}

var cardSorts = map[string]string{
	"first_name":  "lower(first_name) ASC, id ASC",
	"-first_name": "lower(first_name) DESC, id DESC",
	"visits":      "visits ASC, id ASC",
	"-visits":     "visits DESC, id DESC",
	"created_at":  "created_at ASC, id ASC",
	"-created_at": "created_at DESC, id DESC",
	"updated_at":  "updated_at ASC, id ASC",
	"-updated_at": "updated_at DESC, id DESC",
}

// ValidCardSort reports whether sort is an accepted ordering.
func ValidCardSort(sort string) bool {
	_, ok := cardSorts[sort]
	return ok
}

// Create inserts the card, or reports ErrDuplicate when its code is taken.
// The transaction can go on after that.
func (r *CardRepository) Create(ctx context.Context, card *models.Card) error {
	res := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "code"}}, DoNothing: true}).
		Create(card)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrDuplicate
	}
	return nil
}

func (r *CardRepository) Find(ctx context.Context, id uuid.UUID) (*models.Card, error) {
	return r.first(r.db.WithContext(ctx).Where("id = ?", id))
}

// FindAny is Find for the wallets, which also have to hear of a deleted card.
func (r *CardRepository) FindAny(ctx context.Context, id uuid.UUID) (*models.Card, error) {
	var card models.Card
	if err := r.db.WithContext(ctx).First(&card, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}
	return &card, nil
}

// MarkGoogleSaved records that the card is in Google Wallet, or is about to
// be. ErrNotFound means there is no such card.
func (r *CardRepository) MarkGoogleSaved(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Model(&models.Card{}).
		Where("id = ? AND deleted_at IS NULL", id).
		UpdateColumn("google_saved", true)
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrNotFound
	}
	return translate(res.Error)
}

// FindByCode finds a card of the brand. A code of another brand's card is
// not found.
func (r *CardRepository) FindByCode(ctx context.Context, brandID uuid.UUID, code string) (*models.Card, error) {
	return r.first(r.db.WithContext(ctx).Where("brand_id = ? AND code = ?", brandID, code))
}

// FindByCodeForUpdate is FindByCode with the card's row locked until the
// transaction ends, so actions on one card run one after the other.
func (r *CardRepository) FindByCodeForUpdate(ctx context.Context, brandID uuid.UUID, code string) (*models.Card, error) {
	return r.first(r.db.WithContext(ctx).Clauses(forUpdate).Where("brand_id = ? AND code = ?", brandID, code))
}

// FindByEventForUpdate finds and locks the card of the brand that an event
// belongs to.
func (r *CardRepository) FindByEventForUpdate(ctx context.Context, brandID, eventID uuid.UUID) (*models.Card, error) {
	return r.first(r.db.WithContext(ctx).Clauses(forUpdate).
		Where("brand_id = ? AND id = (SELECT card_id FROM card_events WHERE id = ?)", brandID, eventID))
}

func (r *CardRepository) first(q *gorm.DB) (*models.Card, error) {
	var card models.Card
	if err := q.Where("deleted_at IS NULL").First(&card).Error; err != nil {
		return nil, translate(err)
	}
	return &card, nil
}

// SaveState writes what an action changed on a card locked by this
// transaction.
func (r *CardRepository) SaveState(ctx context.Context, card *models.Card) error {
	return translate(r.db.WithContext(ctx).Model(&models.Card{}).
		Where("id = ?", card.ID).
		Updates(map[string]any{
			"stamps":                card.Stamps,
			"round_stamps_required": card.RoundStampsRequired,
			"round_reward":          card.RoundReward,
			"visits":                card.Visits,
			"revision":              card.Revision,
			"updated_at":            card.UpdatedAt,
		}).Error)
}

// RestartEmptyRounds gives the program's cards that have no stamps the new
// rules at once. Cards in the middle of a round keep what they were promised.
func (r *CardRepository) RestartEmptyRounds(ctx context.Context, programID uuid.UUID, stampsRequired int, reward string) error {
	return translate(r.db.WithContext(ctx).Model(&models.Card{}).
		Where("program_id = ? AND stamps = 0 AND deleted_at IS NULL", programID).
		Updates(map[string]any{
			"round_stamps_required": stampsRequired,
			"round_reward":          reward,
			"revision":              gorm.Expr("revision + 1"),
		}).Error)
}

// List returns one page of a brand's cards.
func (r *CardRepository) List(ctx context.Context, brandID uuid.UUID, f CardFilter) ([]models.Card, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.Card{}).Where("brand_id = ? AND deleted_at IS NULL", brandID)
	switch {
	case f.Name != "" && f.Code != "":
		q = q.Where("(first_name ILIKE ? OR code LIKE ?)", "%"+escapeLike(f.Name)+"%", escapeLike(f.Code)+"%")
	case f.Name != "":
		q = q.Where("first_name ILIKE ?", "%"+escapeLike(f.Name)+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	order, ok := cardSorts[f.Sort]
	if !ok {
		order = cardSorts["-updated_at"]
	}
	var cards []models.Card
	err := q.Order(order).Limit(f.PerPage).Offset(f.offset()).Find(&cards).Error
	return cards, total, translate(err)
}

// deleted is what every deletion writes: the first name goes at once, the
// row stays until Purge so a wallet can still be told the card is gone.
func deleted(at time.Time) map[string]any {
	return map[string]any{"deleted_at": at, "first_name": "", "revision": gorm.Expr("revision + 1")}
}

// Delete deletes one card and returns it as it is then, or reports
// ErrNotFound when there is none.
func (r *CardRepository) Delete(ctx context.Context, id uuid.UUID, at time.Time) (*models.Card, error) {
	cards, err := r.delete(ctx, at, "id = ?", id)
	if err != nil {
		return nil, err
	}
	if len(cards) == 0 {
		return nil, ErrNotFound
	}
	return &cards[0], nil
}

// DeleteAllForBrand deletes the brand's cards and returns them.
func (r *CardRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID, at time.Time) ([]models.Card, error) {
	return r.delete(ctx, at, "brand_id = ?", brandID)
}

// DeleteUnstamped deletes the cards made before the given time that were
// never stamped, and returns them.
func (r *CardRepository) DeleteUnstamped(ctx context.Context, madeBefore, at time.Time) ([]models.Card, error) {
	return r.delete(ctx, at, "visits = 0 AND created_at < ?", madeBefore)
}

// DeleteUnused deletes the cards last used before the given time and returns
// them.
func (r *CardRepository) DeleteUnused(ctx context.Context, usedBefore, at time.Time) ([]models.Card, error) {
	return r.delete(ctx, at, "updated_at < ?", usedBefore)
}

func (r *CardRepository) delete(ctx context.Context, at time.Time, where string, arg any) ([]models.Card, error) {
	var cards []models.Card
	err := r.db.WithContext(ctx).Model(&cards).Clauses(clause.Returning{}).
		Where("deleted_at IS NULL").Where(where, arg).
		Updates(deleted(at)).Error
	return cards, translate(err)
}

// Purge removes the rows of the cards deleted before the given time, with
// their events and rewards, and returns how many there were.
func (r *CardRepository) Purge(ctx context.Context, before time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Delete(&models.Card{}, "deleted_at < ?", before)
	return res.RowsAffected, translate(res.Error)
}
