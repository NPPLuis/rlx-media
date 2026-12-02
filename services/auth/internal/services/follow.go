package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
)

// Follow statuses as seen by a viewer. FollowNone means no follow exists.
const (
	FollowNone     = "none"
	FollowPending  = models.FollowPending
	FollowAccepted = models.FollowAccepted
)

// Viewer is whoever is looking. The zero value is a visitor.
type Viewer struct {
	ID   uuid.UUID
	Role string
}

func (v Viewer) isVisitor() bool { return v.ID == uuid.Nil }

// Profile is a user as one viewer sees it.
type Profile struct {
	User *models.User
	// Full is true for the owner and administrators, who see the whole
	// account including the email.
	Full bool
	// Details is true when the viewer may see the profile's private details:
	// the bio, the join date and the follow lists.
	Details   bool
	Followers int64
	Following int64
	// FollowStatus is the viewer's follow of this profile, or empty for a
	// visitor and for the owner.
	FollowStatus string
}

// FollowService manages follows and follow requests.
type FollowService struct {
	store *repositories.Store
}

func NewFollowService(store *repositories.Store) *FollowService {
	return &FollowService{store: store}
}

// Profile returns the user as the viewer may see them.
func (s *FollowService) Profile(ctx context.Context, viewer Viewer, id uuid.UUID) (*Profile, error) {
	user, err := s.store.Users.FindByID(ctx, id)
	if err != nil {
		return nil, userErr(err)
	}
	followers, following, err := s.store.Follows.Counts(ctx, id)
	if err != nil {
		return nil, err
	}
	p := &Profile{
		User:      user,
		Full:      viewer.ID == id || viewer.Role == models.RoleAdmin,
		Followers: followers,
		Following: following,
	}
	if !viewer.isVisitor() && viewer.ID != id {
		p.FollowStatus = FollowNone
		f, err := s.store.Follows.Find(ctx, viewer.ID, id)
		switch {
		case err == nil:
			p.FollowStatus = f.Status
		case !errors.Is(err, repositories.ErrNotFound):
			return nil, err
		}
	}
	p.Details = p.Full || !user.IsPrivate || p.FollowStatus == FollowAccepted
	return p, nil
}

// Follow makes follower follow followee. A public profile is followed at
// once; a private one gets a pending request. Following again returns the
// existing follow unchanged.
func (s *FollowService) Follow(ctx context.Context, followerID, followeeID uuid.UUID) (*models.Follow, error) {
	if followerID == followeeID {
		return nil, ErrCannotFollowSelf
	}
	var follow *models.Follow
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Users.FindByID(ctx, followerID); err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return ErrInvalidToken
			}
			return err
		}
		followee, err := tx.Users.FindByID(ctx, followeeID)
		if err != nil {
			return userErr(err)
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		f := &models.Follow{ID: id, FollowerID: followerID, FolloweeID: followeeID, Status: models.FollowPending, CreatedAt: now}
		if !followee.IsPrivate {
			f.Status = models.FollowAccepted
			f.AcceptedAt = &now
		}
		created, err := tx.Follows.CreateIfAbsent(ctx, f)
		if err != nil {
			return err
		}
		if !created {
			follow, err = tx.Follows.Find(ctx, followerID, followeeID)
			return err
		}
		follow = f
		return emitFollow(ctx, tx, events.TypeFollowCreated, f, now)
	})
	if err != nil {
		return nil, err
	}
	return follow, nil
}

// Unfollow removes the follower's follow or pending request. It is not an
// error when there is none.
func (s *FollowService) Unfollow(ctx context.Context, followerID, followeeID uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := tx.Users.FindByID(ctx, followeeID); err != nil {
			return userErr(err)
		}
		f, err := tx.Follows.Find(ctx, followerID, followeeID)
		if errors.Is(err, repositories.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		return deleteFollow(ctx, tx, f)
	})
}

// AcceptRequest accepts the pending request from follower to owner.
func (s *FollowService) AcceptRequest(ctx context.Context, ownerID, followerID uuid.UUID) (*models.Follow, error) {
	var follow *models.Follow
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		f, err := findFollow(ctx, tx, followerID, ownerID, models.FollowPending)
		if err != nil {
			return err
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		if err := acceptFollow(ctx, tx, f, now); err != nil {
			return err
		}
		follow = f
		return nil
	})
	if err != nil {
		return nil, err
	}
	return follow, nil
}

// DeclineRequest removes the pending request from follower to owner.
func (s *FollowService) DeclineRequest(ctx context.Context, ownerID, followerID uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		f, err := findFollow(ctx, tx, followerID, ownerID, models.FollowPending)
		if err != nil {
			return err
		}
		return deleteFollow(ctx, tx, f)
	})
}

// RemoveFollower removes an accepted follower from the owner.
func (s *FollowService) RemoveFollower(ctx context.Context, ownerID, followerID uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		f, err := findFollow(ctx, tx, followerID, ownerID, models.FollowAccepted)
		if err != nil {
			return err
		}
		return deleteFollow(ctx, tx, f)
	})
}

// Followers pages the user's accepted followers, if the viewer may see them.
func (s *FollowService) Followers(ctx context.Context, viewer Viewer, id uuid.UUID, filter repositories.FollowFilter) ([]repositories.FollowEntry, int64, error) {
	if err := s.ensureDetails(ctx, viewer, id); err != nil {
		return nil, 0, err
	}
	return s.store.Follows.ListFollowers(ctx, id, models.FollowAccepted, filter)
}

// Following pages the people the user follows, if the viewer may see them.
func (s *FollowService) Following(ctx context.Context, viewer Viewer, id uuid.UUID, filter repositories.FollowFilter) ([]repositories.FollowEntry, int64, error) {
	if err := s.ensureDetails(ctx, viewer, id); err != nil {
		return nil, 0, err
	}
	return s.store.Follows.ListFollowing(ctx, id, filter)
}

// Requests pages the pending requests waiting on the owner.
func (s *FollowService) Requests(ctx context.Context, ownerID uuid.UUID, filter repositories.FollowFilter) ([]repositories.FollowEntry, int64, error) {
	return s.store.Follows.ListFollowers(ctx, ownerID, models.FollowPending, filter)
}

func (s *FollowService) ensureDetails(ctx context.Context, viewer Viewer, id uuid.UUID) error {
	p, err := s.Profile(ctx, viewer, id)
	if err != nil {
		return err
	}
	if !p.Details {
		return ErrProfilePrivate
	}
	return nil
}

func findFollow(ctx context.Context, tx *repositories.Store, followerID, followeeID uuid.UUID, status string) (*models.Follow, error) {
	f, err := tx.Follows.Find(ctx, followerID, followeeID)
	if errors.Is(err, repositories.ErrNotFound) || (err == nil && f.Status != status) {
		return nil, ErrFollowNotFound
	}
	return f, err
}

func acceptFollow(ctx context.Context, tx *repositories.Store, f *models.Follow, at time.Time) error {
	f.Status = models.FollowAccepted
	f.AcceptedAt = &at
	if err := tx.Follows.Save(ctx, f); err != nil {
		return err
	}
	return emitFollow(ctx, tx, events.TypeFollowAccepted, f, at)
}

func deleteFollow(ctx context.Context, tx *repositories.Store, f *models.Follow) error {
	if err := tx.Follows.Delete(ctx, f.ID); err != nil {
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrFollowNotFound
		}
		return err
	}
	return emitFollow(ctx, tx, events.TypeFollowDeleted, f, time.Now().UTC())
}

// acceptPending accepts every request waiting on the user, for when a
// private profile becomes public.
func acceptPending(ctx context.Context, tx *repositories.Store, userID uuid.UUID, at time.Time) error {
	pending, err := tx.Follows.FindPendingFor(ctx, userID)
	if err != nil {
		return err
	}
	for i := range pending {
		if err := acceptFollow(ctx, tx, &pending[i], at); err != nil {
			return err
		}
	}
	return nil
}

func emitFollow(ctx context.Context, tx *repositories.Store, eventType string, f *models.Follow, at time.Time) error {
	event, err := events.FollowChanged(eventType, f, at)
	if err != nil {
		return err
	}
	return tx.Outbox.Create(ctx, event)
}
