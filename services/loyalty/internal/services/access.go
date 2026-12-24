package services

import (
	"context"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

// Caller is who a request acts for: an account or a phone of a brand's team.
type Caller struct {
	ID    uuid.UUID
	Admin bool
	// Brand is set for a phone of the team. It can scan cards of that brand and
	// nothing else.
	Brand uuid.UUID
}

// device reports whether the caller is a phone of a brand's team.
func (c Caller) device() bool { return c.Brand != uuid.Nil }

var roleRank = map[string]int{
	models.RoleViewer: 1,
	models.RoleEditor: 2,
	models.RoleOwner:  3,
}

// authorize returns the role the caller acts with on a brand where they hold
// memberRole (empty when they are not a member). Administrators act as the
// owner of every brand that exists. Someone outside the brand gets
// notFound, so the existence of the brand is not revealed.
func authorize(memberRole string, admin, brandKnown bool, need string, notFound error) (string, error) {
	role := memberRole
	if admin && brandKnown {
		role = models.RoleOwner
	}
	if role == "" {
		return "", notFound
	}
	if roleRank[role] < roleRank[need] {
		return "", ErrForbidden
	}
	return role, nil
}

// access checks the caller holds at least need on the brand. notFound is the
// error for a caller outside the brand.
func access(ctx context.Context, store *repositories.Store, caller Caller, brandID uuid.UUID, need string, notFound error) (string, error) {
	if caller.device() {
		return "", notFound
	}
	role, err := store.Members.Role(ctx, brandID, caller.ID)
	if err != nil {
		return "", err
	}
	known := role != ""
	if !known && caller.Admin {
		if known, err = store.Members.BrandKnown(ctx, brandID); err != nil {
			return "", err
		}
	}
	return authorize(role, caller.Admin, known, need, notFound)
}

// mayScan checks that the caller may find cards of the brand, stamp them and
// give their rewards: its editors and owners, and the phones of its team.
func mayScan(ctx context.Context, store *repositories.Store, caller Caller, brandID uuid.UUID) error {
	if caller.device() {
		if caller.Brand != brandID {
			return ErrBrandNotFound
		}
		return nil
	}
	_, err := access(ctx, store, caller, brandID, models.RoleEditor, ErrBrandNotFound)
	return err
}
