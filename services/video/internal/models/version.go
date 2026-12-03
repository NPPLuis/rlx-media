package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ProjectVersion is an earlier state of a project: its frame, frame rate and
// timeline as they were after a save. Saves by one person close together
// update the same version, so a row stands for a stretch of work rather than
// a keystroke.
type ProjectVersion struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProjectID uuid.UUID `gorm:"type:uuid"`
	// Version is the project's version when this state was last saved.
	Version int
	Width   int
	Height  int
	FPS     int `gorm:"column:fps"`
	// Duration is where the timeline's last item ends, in milliseconds.
	Duration int64
	Document json.RawMessage `gorm:"type:jsonb"`
	SavedBy  uuid.UUID       `gorm:"type:uuid"`
	// RestoredFrom is the project version a restore brought back.
	RestoredFrom *int
	// CreatedAt is the first save of the stretch, SavedAt the last one.
	CreatedAt time.Time
	SavedAt   time.Time
}
