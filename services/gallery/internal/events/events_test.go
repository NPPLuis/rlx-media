package events

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
)

func TestTemplateChanged(t *testing.T) {
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	tpl := &models.Template{
		ID: uuid.Must(uuid.NewV7()), BrandID: uuid.New(), AuthorID: uuid.New(), Type: models.TypeDesign,
		Category: "post", Title: "Autumn post", Width: 1080, Height: 1080,
		Document: json.RawMessage(`{"secret":"not in the event"}`),
	}
	row, err := TemplateChanged(TypeTemplatePublished, tpl, at)
	if err != nil {
		t.Fatal(err)
	}
	if row.Topic != TopicTemplates || row.Key != tpl.ID.String() || row.Type != TypeTemplatePublished {
		t.Fatalf("row = %+v", row)
	}
	if strings.Contains(string(row.Payload), "not in the event") {
		t.Fatal("the document was sent")
	}
	var env struct {
		ID         uuid.UUID       `json:"id"`
		Type       string          `json:"type"`
		OccurredAt time.Time       `json:"occurred_at"`
		Data       json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(row.Payload, &env); err != nil {
		t.Fatal(err)
	}
	if env.ID != row.ID || env.Type != row.Type || !env.OccurredAt.Equal(at) {
		t.Fatalf("envelope = %+v", env)
	}
	// Tags and a missing design are explicit, so consumers need no defaults.
	if !strings.Contains(string(env.Data), `"tags":[]`) || !strings.Contains(string(env.Data), `"design_id":null`) {
		t.Fatalf("data = %s", env.Data)
	}
}
