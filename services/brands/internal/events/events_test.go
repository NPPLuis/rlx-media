package events

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

func TestCollaboratorChanged(t *testing.T) {
	member := &models.BrandMember{BrandID: uuid.New(), UserID: uuid.New(), Role: models.RoleViewer}
	at := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	for _, eventType := range []string{TypeCollaboratorAdded, TypeCollaboratorUpdated, TypeCollaboratorRemoved} {
		t.Run(eventType, func(t *testing.T) {
			row, err := CollaboratorChanged(eventType, member, at)
			if err != nil {
				t.Fatal(err)
			}
			if row.Topic != TopicBrands || row.Type != eventType || row.Key != member.BrandID.String() {
				t.Fatalf("row = topic %q type %q key %q", row.Topic, row.Type, row.Key)
			}
			var envelope struct {
				ID   uuid.UUID        `json:"id"`
				Type string           `json:"type"`
				Data CollaboratorData `json:"data"`
			}
			if err := json.Unmarshal(row.Payload, &envelope); err != nil {
				t.Fatal(err)
			}
			want := CollaboratorData{BrandID: member.BrandID, UserID: member.UserID, Role: models.RoleViewer}
			if envelope.ID != row.ID || envelope.Type != eventType || envelope.Data != want {
				t.Fatalf("envelope = %+v, want id %s type %s data %+v", envelope, row.ID, eventType, want)
			}
		})
	}
}
