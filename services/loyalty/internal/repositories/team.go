package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// TeamRepository reads and writes the phones of the brands' teams. A removed
// phone stays in the table for its name, and only Names finds it.
type TeamRepository struct{ db *gorm.DB }

func (r *TeamRepository) Create(ctx context.Context, device *models.TeamDevice) error {
	return translate(r.db.WithContext(ctx).Create(device).Error)
}

// live are the phones that were not removed, and the links that can still be
// opened.
func (r *TeamRepository) live(ctx context.Context, brandID uuid.UUID, now time.Time) *gorm.DB {
	return r.db.WithContext(ctx).Model(&models.TeamDevice{}).
		Where("brand_id = ? AND revoked_at IS NULL AND (joined_at IS NOT NULL OR invite_expires_at > ?)", brandID, now)
}

// List returns one page of the brand's phones, the newest first.
func (r *TeamRepository) List(ctx context.Context, brandID uuid.UUID, now time.Time, page Page) ([]models.TeamDevice, int64, error) {
	var total int64
	if err := r.live(ctx, brandID, now).Count(&total).Error; err != nil {
		return nil, 0, translate(err)
	}
	var devices []models.TeamDevice
	err := r.live(ctx, brandID, now).Order("created_at DESC, id DESC").Limit(page.PerPage).Offset(page.offset()).Find(&devices).Error
	return devices, total, translate(err)
}

// Count returns how many phones and open links the brand has.
func (r *TeamRepository) Count(ctx context.Context, brandID uuid.UUID, now time.Time) (int64, error) {
	var total int64
	err := r.live(ctx, brandID, now).Count(&total).Error
	return total, translate(err)
}

// Join turns the link with this hash into a phone with a token, once.
// ErrNotFound means that the link was used, ran out or never was one.
func (r *TeamRepository) Join(ctx context.Context, inviteHash, tokenHash []byte, now time.Time) (*models.TeamDevice, error) {
	res := r.db.WithContext(ctx).Model(&models.TeamDevice{}).
		Where("invite_hash = ? AND invite_expires_at > ? AND revoked_at IS NULL", inviteHash, now).
		Updates(map[string]any{
			"invite_hash": nil, "invite_expires_at": nil, "token_hash": tokenHash, "joined_at": now, "last_used_at": now,
		})
	if res.Error != nil {
		return nil, translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return r.FindByToken(ctx, tokenHash)
}

// FindByToken finds the phone that has the token with this hash.
func (r *TeamRepository) FindByToken(ctx context.Context, tokenHash []byte) (*models.TeamDevice, error) {
	var device models.TeamDevice
	if err := r.db.WithContext(ctx).First(&device, "token_hash = ?", tokenHash).Error; err != nil {
		return nil, translate(err)
	}
	return &device, nil
}

// Used records that the phone did something, unless it already has since the
// given time.
func (r *TeamRepository) Used(ctx context.Context, id uuid.UUID, now, since time.Time) error {
	return translate(r.db.WithContext(ctx).Model(&models.TeamDevice{}).
		Where("id = ? AND last_used_at < ?", id, since).
		UpdateColumn("last_used_at", now).Error)
}

// Revoke takes the token or the link of a phone away. ErrNotFound means that
// the brand has no such phone.
func (r *TeamRepository) Revoke(ctx context.Context, brandID, id uuid.UUID, now time.Time) error {
	res := r.db.WithContext(ctx).Model(&models.TeamDevice{}).
		Where("id = ? AND brand_id = ? AND revoked_at IS NULL", id, brandID).
		Updates(map[string]any{"invite_hash": nil, "invite_expires_at": nil, "token_hash": nil, "revoked_at": now})
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrNotFound
	}
	return translate(res.Error)
}

// Names returns the names of the phones among the IDs, removed ones too.
func (r *TeamRepository) Names(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	names := map[uuid.UUID]string{}
	if len(ids) == 0 {
		return names, nil
	}
	var devices []models.TeamDevice
	err := r.db.WithContext(ctx).Select("id", "name").Where("id IN ?", ids).Find(&devices).Error
	for _, device := range devices {
		names[device.ID] = device.Name
	}
	return names, translate(err)
}

// DeleteAllForBrand removes the phones of a brand that is gone.
func (r *TeamRepository) DeleteAllForBrand(ctx context.Context, brandID uuid.UUID) error {
	return translate(r.db.WithContext(ctx).Delete(&models.TeamDevice{}, "brand_id = ?", brandID).Error)
}

// PurgeInvites removes the links that ran out before the given time without
// being opened. No card knows them.
func (r *TeamRepository) PurgeInvites(ctx context.Context, before time.Time) error {
	return translate(r.db.WithContext(ctx).Delete(&models.TeamDevice{}, "joined_at IS NULL AND coalesce(invite_expires_at, revoked_at) < ?", before).Error)
}
