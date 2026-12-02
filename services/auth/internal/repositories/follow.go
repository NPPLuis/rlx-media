package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
)

type FollowRepository struct{ db *gorm.DB }

// FollowFilter orders and pages a list of people around a follow relation.
type FollowFilter struct {
	Sort    string // one of the keys of followSorts
	Page    int
	PerPage int
}

// FollowEntry is one person in a followers, following or requests list,
// with the time the relation started (accepted or requested).
type FollowEntry struct {
	User models.User
	At   time.Time
}

// followSorts orders by the relation's time column, passed in as %s, or by
// the person's name.
var followSorts = map[string]string{
	"date":  "at ASC, u.id ASC",
	"-date": "at DESC, u.id DESC",
	"name":  "lower(u.name) ASC, u.id ASC",
	"-name": "lower(u.name) DESC, u.id DESC",
}

// ValidFollowSort reports whether sort is an accepted ordering.
func ValidFollowSort(sort string) bool {
	_, ok := followSorts[sort]
	return ok
}

// CreateIfAbsent inserts the follow unless the pair already exists. It
// reports whether a row was inserted, so concurrent follows of the same
// person do not fail.
func (r *FollowRepository) CreateIfAbsent(ctx context.Context, f *models.Follow) (bool, error) {
	res := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "follower_id"}, {Name: "followee_id"}}, DoNothing: true}).
		Create(f)
	return res.RowsAffected == 1, translate(res.Error)
}

// Find returns the follow from follower to followee, locked for the rest of
// the transaction so that accepting and removing it cannot interleave.
func (r *FollowRepository) Find(ctx context.Context, followerID, followeeID uuid.UUID) (*models.Follow, error) {
	var f models.Follow
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&f, "follower_id = ? AND followee_id = ?", followerID, followeeID).Error
	if err != nil {
		return nil, translate(err)
	}
	return &f, nil
}

// FindPendingFor returns, locked, every request waiting on the followee.
func (r *FollowRepository) FindPendingFor(ctx context.Context, followeeID uuid.UUID) ([]models.Follow, error) {
	var out []models.Follow
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("followee_id = ? AND status = ?", followeeID, models.FollowPending).
		Order("created_at ASC, id ASC").
		Find(&out).Error
	return out, translate(err)
}

func (r *FollowRepository) Save(ctx context.Context, f *models.Follow) error {
	return translate(r.db.WithContext(ctx).Save(f).Error)
}

func (r *FollowRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Delete(&models.Follow{}, "id = ?", id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Counts returns how many accepted followers the user has and how many
// people the user follows with an accepted follow.
func (r *FollowRepository) Counts(ctx context.Context, userID uuid.UUID) (followers, following int64, err error) {
	row := struct{ Followers, Following int64 }{}
	err = r.db.WithContext(ctx).Raw(`
SELECT
  count(*) FILTER (WHERE followee_id = @id) AS followers,
  count(*) FILTER (WHERE follower_id = @id) AS following
FROM follows
WHERE status = @accepted AND (followee_id = @id OR follower_id = @id)`,
		map[string]any{"id": userID, "accepted": models.FollowAccepted}).Scan(&row).Error
	return row.Followers, row.Following, translate(err)
}

// ListFollowers pages the people following the user with the given status:
// accepted followers, or pending requests.
func (r *FollowRepository) ListFollowers(ctx context.Context, userID uuid.UUID, status string, f FollowFilter) ([]FollowEntry, int64, error) {
	return r.list(ctx, "f.follower_id", "f.followee_id", userID, status, f)
}

// ListFollowing pages the people the user follows with an accepted follow.
func (r *FollowRepository) ListFollowing(ctx context.Context, userID uuid.UUID, f FollowFilter) ([]FollowEntry, int64, error) {
	return r.list(ctx, "f.followee_id", "f.follower_id", userID, models.FollowAccepted, f)
}

// list joins the people on the other side of userID's follows. person and
// self are fixed column names, never user input.
func (r *FollowRepository) list(ctx context.Context, person, self string, userID uuid.UUID, status string, f FollowFilter) ([]FollowEntry, int64, error) {
	at := "f.created_at"
	if status == models.FollowAccepted {
		at = "f.accepted_at"
	}
	base := r.db.WithContext(ctx).Table("follows AS f").
		Joins("JOIN users AS u ON u.id = "+person).
		Where(self+" = ? AND f.status = ?", userID, status)

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}

	order, ok := followSorts[f.Sort]
	if !ok {
		order = followSorts["-date"]
	}
	var rows []struct {
		models.User
		At time.Time
	}
	err := base.Session(&gorm.Session{}).
		Select("u.*, " + at + " AS at").
		Order(order).
		Limit(f.PerPage).Offset((f.Page - 1) * f.PerPage).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, translate(err)
	}
	out := make([]FollowEntry, len(rows))
	for i, row := range rows {
		out[i] = FollowEntry{User: row.User, At: row.At}
	}
	return out, total, nil
}
