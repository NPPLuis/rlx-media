package repositories

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// AppleRepository knows which devices hold which cards in Apple Wallet.
type AppleRepository struct{ db *gorm.DB }

// Register records that a device holds a card, and where it takes
// notifications. It reports whether that is new.
func (r *AppleRepository) Register(ctx context.Context, device *models.AppleDevice, cardID uuid.UUID) (bool, error) {
	db := r.db.WithContext(ctx)
	err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"push_token", "updated_at"}),
	}).Create(device).Error
	if err != nil {
		return false, translate(err)
	}
	res := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&models.AppleRegistration{DeviceID: device.ID, CardID: cardID})
	return res.RowsAffected == 1, translate(res.Error)
}

// Unregister forgets that a device holds a card, and the device with its last
// one.
func (r *AppleRepository) Unregister(ctx context.Context, deviceID string, cardID uuid.UUID) error {
	db := r.db.WithContext(ctx)
	if err := db.Delete(&models.AppleRegistration{}, "device_id = ? AND card_id = ?", deviceID, cardID).Error; err != nil {
		return translate(err)
	}
	return translate(db.Delete(&models.AppleDevice{},
		"id = ? AND NOT EXISTS (SELECT 1 FROM apple_registrations WHERE device_id = ?)", deviceID, deviceID).Error)
}

// Devices returns the devices that hold a card.
func (r *AppleRepository) Devices(ctx context.Context, cardID uuid.UUID) ([]models.AppleDevice, error) {
	var devices []models.AppleDevice
	err := r.db.WithContext(ctx).
		Where("id IN (SELECT device_id FROM apple_registrations WHERE card_id = ?)", cardID).
		Order("id").Find(&devices).Error
	return devices, translate(err)
}

// Forget removes a device that takes no more notifications under a push
// token. One that has registered again with another stays.
func (r *AppleRepository) Forget(ctx context.Context, device *models.AppleDevice) error {
	return translate(r.db.WithContext(ctx).Delete(&models.AppleDevice{}, "id = ? AND push_token = ?", device.ID, device.PushToken).Error)
}

// ForgetIdle removes the devices that hold no card any more, as when their
// last one was deleted for good.
func (r *AppleRepository) ForgetIdle(ctx context.Context) error {
	return translate(r.db.WithContext(ctx).Delete(&models.AppleDevice{},
		"NOT EXISTS (SELECT 1 FROM apple_registrations a WHERE a.device_id = apple_devices.id)").Error)
}

// Hold returns which of the cards are in Apple Wallet on some device.
func (r *AppleRepository) Hold(ctx context.Context, cardIDs []uuid.UUID) (map[uuid.UUID]bool, error) {
	held := map[uuid.UUID]bool{}
	if len(cardIDs) == 0 {
		return held, nil
	}
	var ids []uuid.UUID
	err := r.db.WithContext(ctx).Model(&models.AppleRegistration{}).Distinct().
		Where("card_id IN ?", cardIDs).Pluck("card_id", &ids).Error
	for _, id := range ids {
		held[id] = true
	}
	return held, translate(err)
}

// ChangedCard is a card and when it last looked different.
type ChangedCard struct {
	ID      uuid.UUID
	Changed time.Time
}

// changedAt is when a card last looked different: when it was used or deleted,
// or its program was changed or closed. GREATEST leaves out what is NULL.
const changedAt = "GREATEST(c.updated_at, c.deleted_at, p.updated_at, p.closed_at)"

// Changed returns the cards of a device that look different since the given
// time, the last change first.
func (r *AppleRepository) Changed(ctx context.Context, deviceID string, since time.Time) ([]ChangedCard, error) {
	var cards []ChangedCard
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.id, `+changedAt+` AS changed
		FROM apple_registrations a JOIN cards c ON c.id = a.card_id JOIN programs p ON p.id = c.program_id
		WHERE a.device_id = ? AND `+changedAt+` > ?
		ORDER BY changed DESC, c.id`, deviceID, since).Scan(&cards).Error
	return cards, translate(err)
}

// ChangedAt returns when a card last looked different.
func (r *AppleRepository) ChangedAt(ctx context.Context, cardID uuid.UUID) (time.Time, error) {
	var found []ChangedCard
	err := r.db.WithContext(ctx).Raw(`
		SELECT c.id, `+changedAt+` AS changed FROM cards c JOIN programs p ON p.id = c.program_id WHERE c.id = ?`, cardID).
		Scan(&found).Error
	if err != nil {
		return time.Time{}, translate(err)
	}
	if len(found) == 0 {
		return time.Time{}, ErrNotFound
	}
	return found[0].Changed, nil
}
