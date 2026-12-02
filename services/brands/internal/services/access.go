package services

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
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
// owner of every brand. Someone outside the brand gets ErrBrandNotFound, so
// the existence of a brand is not revealed to them.
func authorize(memberRole string, admin bool, need string) (string, error) {
	role := memberRole
	if admin {
		role = models.RoleOwner
	}
	if role == "" {
		return "", ErrBrandNotFound
	}
	if roleRank[role] < roleRank[need] {
		return "", ErrForbidden
	}
	return role, nil
}

// access loads the brand for the caller and checks they hold at least need.
// The returned row carries the role the caller acts with.
func access(ctx context.Context, store *repositories.Store, caller Caller, brandID uuid.UUID, need string) (*repositories.BrandRow, error) {
	row, err := store.Brands.FindRow(ctx, brandID, caller.ID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrBrandNotFound
	}
	if err != nil {
		return nil, err
	}
	if row.Role, err = authorize(row.Role, caller.Admin, need); err != nil {
		return nil, err
	}
	return row, nil
}
