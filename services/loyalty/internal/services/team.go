package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

const (
	// inviteTime is how long the link of a new phone can be opened.
	inviteTime = 15 * time.Minute
	// maxTeamDevices is how many phones and open links a brand can have.
	maxTeamDevices = 50
	// usedPrecision is how exactly last_used_at is kept. A phone at the counter
	// would otherwise write it with every request.
	usedPrecision = time.Minute
)

// TeamService manages the phones of the brands' teams, which scan cards
// without an account.
type TeamService struct {
	store     *repositories.Store
	addresses Addresses
	now       func() time.Time
}

// NewTeamService builds the service.
func NewTeamService(store *repositories.Store, addresses Addresses) *TeamService {
	return &TeamService{store: store, addresses: addresses, now: utcNow}
}

// Invite makes a phone and returns the link that has to be opened on it, once
// and within inviteTime. Owners may.
func (s *TeamService) Invite(ctx context.Context, caller Caller, brandID uuid.UUID, name string) (*models.TeamDevice, string, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, "", err
	}
	code, hash := newSecret()
	now := s.now()
	expires := now.Add(inviteTime)
	device := &models.TeamDevice{
		ID: id, BrandID: brandID, Name: cleanName(name), InviteHash: hash, InviteExpiresAt: &expires, CreatedBy: caller.ID, CreatedAt: now,
	}
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleOwner, ErrBrandNotFound); err != nil {
			return err
		}
		// Locked against being deleted meanwhile, and so that two links cannot
		// both be the last one allowed.
		if _, err := tx.Programs.FindByBrandForUpdate(ctx, brandID); err != nil {
			return programErr(err)
		}
		count, err := tx.Team.Count(ctx, brandID, now)
		if err != nil {
			return err
		}
		if count >= maxTeamDevices {
			return ErrTooManyDevices
		}
		return tx.Team.Create(ctx, device)
	})
	if err != nil {
		return nil, "", err
	}
	return device, s.addresses.Invite(code), nil
}

// List returns one page of the brand's phones and open links. Owners may.
func (s *TeamService) List(ctx context.Context, caller Caller, brandID uuid.UUID, page repositories.Page) ([]models.TeamDevice, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleOwner, ErrBrandNotFound); err != nil {
		return nil, 0, err
	}
	return s.store.Team.List(ctx, brandID, s.now(), page)
}

// Remove takes a phone off the team, or a link back before it is opened. From
// then on it can do nothing. Owners may.
func (s *TeamService) Remove(ctx context.Context, caller Caller, brandID, id uuid.UUID) error {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleOwner, ErrBrandNotFound); err != nil {
		return err
	}
	return deviceErr(s.store.Team.Revoke(ctx, brandID, id, s.now()))
}

// Join opens a link and returns the token of the phone it was opened on. The
// token is not stored and cannot be read again.
func (s *TeamService) Join(ctx context.Context, code string) (token string, err error) {
	token, hash := newSecret()
	_, err = s.store.Team.Join(ctx, hashSecret(code), hash, s.now())
	if errors.Is(err, repositories.ErrNotFound) {
		return "", ErrInviteNotFound
	}
	if err != nil {
		return "", err
	}
	return token, nil
}

// Authenticate finds the phone a token belongs to. One that is removed or
// never was is ErrInvalidToken.
func (s *TeamService) Authenticate(ctx context.Context, token string) (*models.TeamDevice, error) {
	device, err := s.store.Team.FindByToken(ctx, hashSecret(token))
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	now := s.now()
	return device, s.store.Team.Used(ctx, device.ID, now, now.Add(-usedPrecision))
}

// TeamPhone is a phone of the team and where it scans.
type TeamPhone struct {
	Device models.TeamDevice
	// Brand is the brand's name on the card.
	Brand   string
	Program models.Program
}

// Phone returns what a phone of the team shows about itself.
func (s *TeamService) Phone(ctx context.Context, device *models.TeamDevice) (*TeamPhone, error) {
	program, err := s.store.Programs.FindByBrand(ctx, device.BrandID)
	if err != nil {
		return nil, programErr(err)
	}
	brand, err := brandName(ctx, s.store, program)
	if err != nil {
		return nil, err
	}
	return &TeamPhone{Device: *device, Brand: brand, Program: *program}, nil
}

// Leave takes the phone itself off the team.
func (s *TeamService) Leave(ctx context.Context, device *models.TeamDevice) error {
	return deviceErr(s.store.Team.Revoke(ctx, device.BrandID, device.ID, s.now()))
}

// DeviceCaller is who a request of a phone of the team acts for.
func DeviceCaller(device *models.TeamDevice) Caller {
	return Caller{ID: device.ID, Brand: device.BrandID}
}

// newSecret returns 32 random bytes as text, and the hash that is stored of
// them. They are too many to guess, so the hash needs no salt and no work.
func newSecret() (string, []byte) {
	raw := make([]byte, 32)
	rand.Read(raw) // never fails
	secret := base64.RawURLEncoding.EncodeToString(raw)
	return secret, hashSecret(secret)
}

func hashSecret(secret string) []byte {
	sum := sha256.Sum256([]byte(secret))
	return sum[:]
}

func deviceErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrDeviceNotFound
	}
	return err
}
