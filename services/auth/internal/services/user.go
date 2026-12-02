package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
)

// ProfileUpdate changes only the fields that are set.
type ProfileUpdate struct {
	Name      *string
	Bio       *string
	AvatarURL *string
	IsPrivate *bool
}

// UserService manages existing accounts.
type UserService struct {
	store *repositories.Store
}

func NewUserService(store *repositories.Store) *UserService {
	return &UserService{store: store}
}

func (s *UserService) Get(ctx context.Context, id uuid.UUID) (*models.User, error) {
	user, err := s.store.Users.FindByID(ctx, id)
	return user, userErr(err)
}

func (s *UserService) List(ctx context.Context, filter repositories.UserFilter) ([]models.User, int64, error) {
	return s.store.Users.List(ctx, filter)
}

func (s *UserService) UpdateProfile(ctx context.Context, id uuid.UUID, in ProfileUpdate) (*models.User, error) {
	return s.change(ctx, id, func(tx *repositories.Store, user *models.User) error {
		if in.Name != nil {
			user.Name = strings.TrimSpace(*in.Name)
		}
		if in.Bio != nil {
			user.Bio = strings.TrimSpace(*in.Bio)
		}
		if in.AvatarURL != nil {
			user.AvatarURL = strings.TrimSpace(*in.AvatarURL)
		}
		if in.IsPrivate != nil {
			// Going public lets in everyone who was waiting.
			if user.IsPrivate && !*in.IsPrivate {
				if err := acceptPending(ctx, tx, user.ID, time.Now().UTC().Truncate(time.Microsecond)); err != nil {
					return err
				}
			}
			user.IsPrivate = *in.IsPrivate
		}
		return nil
	})
}

// SetRole changes a user's role. The last administrator cannot be demoted.
func (s *UserService) SetRole(ctx context.Context, id uuid.UUID, role string) (*models.User, error) {
	return s.change(ctx, id, func(tx *repositories.Store, user *models.User) error {
		if user.Role == models.RoleAdmin && role != models.RoleAdmin {
			if err := ensureAnotherAdmin(ctx, tx); err != nil {
				return err
			}
		}
		user.Role = role
		return nil
	})
}

// ChangePassword verifies the current password, stores the new one and signs
// the user out everywhere.
func (s *UserService) ChangePassword(ctx context.Context, id uuid.UUID, current, next string) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		user, err := tx.Users.FindByID(ctx, id)
		if err != nil {
			return userErr(err)
		}
		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(current)) != nil {
			return ErrWrongPassword
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(next), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		user.PasswordHash = string(hash)
		user.UpdatedAt = now
		if err := tx.Users.Save(ctx, user); err != nil {
			return err
		}
		return tx.RefreshTokens.RevokeAllForUser(ctx, id, now)
	})
}

// Delete removes the account and announces it. The last administrator cannot
// be deleted.
func (s *UserService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		user, err := tx.Users.FindByID(ctx, id)
		if err != nil {
			return userErr(err)
		}
		if user.Role == models.RoleAdmin {
			if err := ensureAnotherAdmin(ctx, tx); err != nil {
				return err
			}
		}
		if err := tx.Users.Delete(ctx, id); err != nil {
			return userErr(err)
		}
		event, err := events.UserDeleted(id, time.Now().UTC())
		if err != nil {
			return err
		}
		return tx.Outbox.Create(ctx, event)
	})
}

// change loads the user, applies mutate, saves and emits user.updated in one
// transaction.
func (s *UserService) change(ctx context.Context, id uuid.UUID, mutate func(*repositories.Store, *models.User) error) (*models.User, error) {
	var user *models.User
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		var err error
		if user, err = tx.Users.FindByID(ctx, id); err != nil {
			return userErr(err)
		}
		before := *user
		if err := mutate(tx, user); err != nil {
			return err
		}
		if *user == before {
			return nil
		}
		user.UpdatedAt = time.Now().UTC().Truncate(time.Microsecond)
		if err := tx.Users.Save(ctx, user); err != nil {
			return err
		}
		event, err := events.UserChanged(events.TypeUserUpdated, user, user.UpdatedAt)
		if err != nil {
			return err
		}
		return tx.Outbox.Create(ctx, event)
	})
	if err != nil {
		return nil, err
	}
	return user, nil
}

func ensureAnotherAdmin(ctx context.Context, tx *repositories.Store) error {
	admins, err := tx.Users.CountByRole(ctx, models.RoleAdmin)
	if err != nil {
		return err
	}
	if admins <= 1 {
		return ErrLastAdmin
	}
	return nil
}

func userErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrUserNotFound
	}
	return err
}
