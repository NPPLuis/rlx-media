package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// DesignVersion is an earlier state of a design: its size and document as
// they were after a save. Saves by one person close together update the same
// version, so a row stands for a stretch of work rather than a keystroke.
type DesignVersion struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	DesignID uuid.UUID `gorm:"type:uuid"`
	// Version is the design's version when this state was last saved.
	Version  int
	Width    int
	Height   int
	Document json.RawMessage `gorm:"type:jsonb"`
	SavedBy  uuid.UUID       `gorm:"type:uuid"`
	// RestoredFrom is the design version a restore brought back.
	RestoredFrom *int
	// CreatedAt is the first save of the stretch, SavedAt the last one.
	CreatedAt time.Time
	SavedAt   time.Time
}
