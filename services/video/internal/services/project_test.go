package services

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

func ptr[T any](v T) *T { return &v }

const storedTimeline = `{"tracks": [{"id": "main", "kind": "video", "name": "Main", "items": [{"id": "a", "type": "clip", "resource_id": "01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77", "media": "video", "start": 0, "end": 4000}]}]}`

func TestApplyUpdate(t *testing.T) {
	base := func() *models.Project {
		return &models.Project{Name: "Autumn roast", Width: 1920, Height: 1080, FPS: 30, Duration: 4000, Document: json.RawMessage(storedTimeline)}
	}
	longer := json.RawMessage(`{"tracks":[{"id":"main","kind":"video","name":"Main","items":[{"id":"a","type":"clip","resource_id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77","media":"video","start":0,"end":6000}]}]}`)
	tests := []struct {
		name        string
		update      ProjectUpdate
		duration    int64
		wantChanged bool
		check       func(t *testing.T, p *models.Project)
	}{
		{"nothing set", ProjectUpdate{}, 0, false, nil},
		{"same name after trimming", ProjectUpdate{Name: ptr("  Autumn roast ")}, 0, false, nil},
		{"same timeline, other formatting and key order",
			ProjectUpdate{Document: ptr(json.RawMessage(`{"tracks":[{"items":[{"end":4000,"start":0,"media":"video","resource_id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77","type":"clip","id":"a"}],"name":"Main","kind":"video","id":"main"}]}`))},
			4000, false, nil},
		{"same size and rate", ProjectUpdate{Width: ptr(1920), Height: ptr(1080), FPS: ptr(30)}, 0, false, nil},
		{"new frame rate", ProjectUpdate{FPS: ptr(25)}, 0, true, func(t *testing.T, p *models.Project) {
			if p.FPS != 25 || p.Width != 1920 {
				t.Fatalf("project = %+v", p)
			}
		}},
		{"new height", ProjectUpdate{Height: ptr(1920)}, 0, true, func(t *testing.T, p *models.Project) {
			if p.Height != 1920 || p.Width != 1920 {
				t.Fatalf("size = %dx%d", p.Width, p.Height)
			}
		}},
		{"longer clip", ProjectUpdate{Document: &longer}, 6000, true, func(t *testing.T, p *models.Project) {
			if p.Duration != 6000 || string(p.Document) != string(longer) {
				t.Fatalf("duration %d, document %s", p.Duration, p.Document)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := base()
			changed, err := applyUpdate(p, tt.update, tt.duration)
			if err != nil {
				t.Fatal(err)
			}
			if changed != tt.wantChanged {
				t.Fatalf("changed = %v, want %v", changed, tt.wantChanged)
			}
			if tt.check != nil {
				tt.check(t, p)
			}
		})
	}
}

func TestCheckDocument(t *testing.T) {
	if doc, d, err := checkDocument(json.RawMessage(storedTimeline)); err != nil || d != 4000 || len(doc.Tracks) != 1 {
		t.Fatalf("duration %d, err %v", d, err)
	}
	_, _, err := checkDocument(json.RawMessage(`{"tracks":[{"id":"main","kind":"video","name":"Main","items":[{"id":"a","type":"clip","resource_id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77","media":"video","start":5000,"end":4000}]}]}`))
	var invalid *DocumentError
	if !errors.Is(err, ErrInvalidDocument) || !errors.As(err, &invalid) || invalid.Fields["document.tracks[0].items[0].end"] != "must be after start" {
		t.Fatalf("err = %v (%+v)", err, invalid)
	}
}

func TestMediaKind(t *testing.T) {
	tests := []struct {
		contentType string
		want        string
	}{
		{"video/mp4", models.MediaVideo},
		{"video/quicktime", models.MediaVideo},
		{"video/webm", models.MediaVideo},
		{"audio/mpeg", models.MediaAudio},
		{"audio/mp4", models.MediaAudio},
		{"application/ogg", models.MediaAudio},
		{"image/png", models.MediaImage},
		{"image/jpeg", models.MediaImage},
		{"text/plain; charset=utf-8", ""},
		{"image/svg+xml", ""},
		{"image/svg+xml; charset=utf-8", ""},
		{"application/pdf", ""},
		{"", ""},
		{"not a type", ""},
	}
	for _, tt := range tests {
		if got := MediaKind(tt.contentType); got != tt.want {
			t.Errorf("MediaKind(%q) = %q, want %q", tt.contentType, got, tt.want)
		}
	}
}
