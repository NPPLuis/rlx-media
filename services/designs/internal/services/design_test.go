package services

import (
	"encoding/json"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
)

func ptr[T any](v T) *T { return &v }

func TestApplyUpdate(t *testing.T) {
	// PostgreSQL hands jsonb back in its own formatting.
	stored := json.RawMessage(`{"nodes": [{"id": "a", "x": 10}], "background": "#ffffff"}`)
	base := func() *models.Design {
		return &models.Design{Name: "Autumn post", Width: 1080, Height: 1080, Document: stored}
	}
	tests := []struct {
		name        string
		update      DesignUpdate
		wantChanged bool
		check       func(t *testing.T, d *models.Design)
	}{
		{"nothing set", DesignUpdate{}, false, nil},
		{"same name after trimming", DesignUpdate{Name: ptr("  Autumn post ")}, false, nil},
		{"same document, other formatting and key order", DesignUpdate{Document: ptr(json.RawMessage(`{"background":"#ffffff","nodes":[{"x":10,"id":"a"}]}`))}, false, nil},
		{"same size", DesignUpdate{Width: ptr(1080), Height: ptr(1080)}, false, nil},
		{"new name", DesignUpdate{Name: ptr("Winter post")}, true, func(t *testing.T, d *models.Design) {
			if d.Name != "Winter post" {
				t.Fatalf("name = %q", d.Name)
			}
		}},
		{"new height", DesignUpdate{Height: ptr(1920)}, true, func(t *testing.T, d *models.Design) {
			if d.Height != 1920 || d.Width != 1080 {
				t.Fatalf("size = %dx%d", d.Width, d.Height)
			}
		}},
		{"moved node", DesignUpdate{Document: ptr(json.RawMessage(`{"background":"#ffffff","nodes":[{"id":"a","x":12}]}`))}, true, func(t *testing.T, d *models.Design) {
			if string(d.Document) != `{"background":"#ffffff","nodes":[{"id":"a","x":12}]}` {
				t.Fatalf("document = %s", d.Document)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := base()
			changed, err := applyUpdate(d, tt.update)
			if err != nil {
				t.Fatal(err)
			}
			if changed != tt.wantChanged {
				t.Fatalf("changed = %v, want %v", changed, tt.wantChanged)
			}
			if tt.check != nil {
				tt.check(t, d)
			}
		})
	}
}
