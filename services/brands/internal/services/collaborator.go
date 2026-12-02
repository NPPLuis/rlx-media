package services

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
)

// CollaboratorService manages who has access to a brand.
type CollaboratorService struct {
	store *repositories.Store
}

// NewCollaboratorService builds the service.
func NewCollaboratorService(store *repositories.Store) *CollaboratorService {
	return &CollaboratorService{store: store}
}

// List returns the brand's members, the owner first. Any member may.
func (s *CollaboratorService) List(ctx context.Context, caller Caller, brandID uuid.UUID, page repositories.Page) ([]repositories.CollaboratorRow, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer); err != nil {
		return nil, 0, err
	}
	return s.store.Members.List(ctx, brandID, page)
}

// Add gives the account with this email a role on the brand. Only the owner
// may. The account must be known to this service, which learns of accounts
// from the auth events.
func (s *CollaboratorService) Add(ctx context.Context, caller Caller, brandID uuid.UUID, email, role string) (*repositories.CollaboratorRow, error) {
	var userID uuid.UUID
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleOwner); err != nil {
			return err
		}
		user, err := tx.Users.FindByEmail(ctx, email)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrUserNotFound
		}
		if err != nil {
			return err
		}
		userID = user.ID
		member := &models.BrandMember{
			BrandID:   brandID,
			UserID:    user.ID,
			Role:      role,
			CreatedAt: time.Now().UTC().Truncate(time.Microsecond),
		}
		if err := tx.Members.Create(ctx, member); err != nil {
			if errors.Is(err, repositories.ErrDuplicate) {
				return ErrAlreadyCollaborator
			}
			return err
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.CollaboratorChanged(events.TypeCollaboratorAdded, member, member.CreatedAt)
		})
	})
	if err != nil {
		return nil, err
	}
	return s.store.Members.FindRow(ctx, brandID, userID)
}

// SetRole changes a collaborator's role. Only the owner may, and the owner's
// own role cannot change.
func (s *CollaboratorService) SetRole(ctx context.Context, caller Caller, brandID, userID uuid.UUID, role string) (*repositories.CollaboratorRow, error) {
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleOwner); err != nil {
			return err
		}
		member, err := tx.Members.Find(ctx, brandID, userID)
		if err != nil {
			return collaboratorErr(err)
		}
		if member.Role == models.RoleOwner {
			return ErrOwnerImmutable
		}
		if member.Role == role {
			return nil
		}
		if err := tx.Members.SetRole(ctx, brandID, userID, role); err != nil {
			return collaboratorErr(err)
		}
		member.Role = role
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.CollaboratorChanged(events.TypeCollaboratorUpdated, member, time.Now().UTC())
		})
	})
	if err != nil {
		return nil, err
	}
	return s.store.Members.FindRow(ctx, brandID, userID)
}

// Remove takes a collaborator off the brand. The owner may remove anyone
// but themselves; any member may remove themselves, which is leaving.
func (s *CollaboratorService) Remove(ctx context.Context, caller Caller, brandID, userID uuid.UUID) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		need := models.RoleOwner
		if userID == caller.ID {
			need = models.RoleViewer
		}
		if _, err := access(ctx, tx, caller, brandID, need); err != nil {
			return err
		}
		member, err := tx.Members.Find(ctx, brandID, userID)
		if err != nil {
			return collaboratorErr(err)
		}
		if member.Role == models.RoleOwner {
			return ErrOwnerImmutable
		}
		if err := tx.Members.Delete(ctx, brandID, userID); err != nil {
			return collaboratorErr(err)
		}
		return emit(ctx, tx, func() (*models.OutboxEvent, error) {
			return events.CollaboratorChanged(events.TypeCollaboratorRemoved, member, time.Now().UTC())
		})
	})
}

func collaboratorErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrCollaboratorNotFound
	}
	return err
}
