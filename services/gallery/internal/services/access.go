package services

import (
	"context"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/repositories"
)

// Caller is the account a request acts for.
type Caller struct {
	ID    uuid.UUID
	Admin bool
}

var roleRank = map[string]int{
	models.RoleViewer: 1,
	models.RoleEditor: 2,
	models.RoleOwner:  3,
}

// authorize returns the role the caller acts with on a brand where they hold
// memberRole (empty when they are not a member). Administrators act as the
// owner of every brand that exists. Someone outside the brand gets
// notFound, so the existence of the brand or design is not revealed; a
// member whose role is too low gets forbidden.
func authorize(memberRole string, admin, brandKnown bool, need string, notFound, forbidden error) (string, error) {
	role := memberRole
	if admin && brandKnown {
		role = models.RoleOwner
	}
	if role == "" {
		return "", notFound
	}
	if roleRank[role] < roleRank[need] {
		return "", forbidden
	}
	return role, nil
}

// access checks the caller holds at least need on the brand. notFound is the
// error for a caller outside the brand, forbidden for one whose role is too
// low.
func access(ctx context.Context, store *repositories.Store, caller Caller, brandID uuid.UUID, need string, notFound, forbidden error) (string, error) {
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
	return authorize(role, caller.Admin, known, need, notFound, forbidden)
}

// canManage reports whether the caller may change or delete the template:
// its author, an editor or owner of its brand, or an administrator.
func canManage(ctx context.Context, store *repositories.Store, caller Caller, t *models.Template) (bool, error) {
	if caller.Admin || caller.ID == t.AuthorID {
		return true, nil
	}
	role, err := store.Members.Role(ctx, t.BrandID, caller.ID)
	if err != nil {
		return false, err
	}
	return roleRank[role] >= roleRank[models.RoleEditor], nil
}
