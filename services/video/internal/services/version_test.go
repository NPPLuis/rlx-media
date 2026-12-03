package services

import (
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

func TestExtends(t *testing.T) {
	ana, ben := uuid.New(), uuid.New()
	start := time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC)
	restored := 2
	latest := func(change func(*models.ProjectVersion)) *models.ProjectVersion {
		v := &models.ProjectVersion{Version: 4, SavedBy: ana, CreatedAt: start, SavedAt: start.Add(time.Minute)}
		if change != nil {
			change(v)
		}
		return v
	}
	tests := []struct {
		name    string
		latest  *models.ProjectVersion
		by      uuid.UUID
		at      time.Time
		version int
		want    bool
	}{
		{"same person, straight after", latest(nil), ana, start.Add(2 * time.Minute), 5, true},
		{"just inside the window", latest(nil), ana, start.Add(VersionWindow - time.Second), 5, true},
		{"window over", latest(nil), ana, start.Add(VersionWindow), 5, false},
		{"another person", latest(nil), ben, start.Add(time.Minute), 5, false},
		{"a save in between", latest(nil), ana, start.Add(time.Minute), 6, false},
		{"latest is a restore", latest(func(v *models.ProjectVersion) { v.RestoredFrom = &restored }), ana, start.Add(time.Minute), 5, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extends(tt.latest, tt.by, tt.at, tt.version); got != tt.want {
				t.Fatalf("extends = %v, want %v", got, tt.want)
			}
		})
	}
}
