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

func TestResourceChanged(t *testing.T) {
	folder := uuid.New()
	r := &models.Resource{ID: uuid.New(), BrandID: uuid.New(), Name: "logo.svg", ContentType: "image/svg+xml", SizeBytes: 120, FolderID: &folder, UploadedBy: uuid.New()}
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		tags []string
		want string
	}{
		{"no tags is an empty list", nil, `[]`},
		{"tags", []string{"logo", "print"}, `["logo","print"]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, err := ResourceChanged(TypeResourceUpdated, r, tt.tags, at)
			if err != nil {
				t.Fatal(err)
			}
			if row.Type != TypeResourceUpdated || row.Key != r.BrandID.String() {
				t.Fatalf("row = type %q key %q", row.Type, row.Key)
			}
			var envelope struct {
				Data map[string]json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(row.Payload, &envelope); err != nil {
				t.Fatal(err)
			}
			if got := string(envelope.Data["tags"]); got != tt.want {
				t.Fatalf("tags = %s, want %s", got, tt.want)
			}
			if got := string(envelope.Data["folder_id"]); got != `"`+folder.String()+`"` {
				t.Fatalf("folder_id = %s", got)
			}
		})
	}
}

func TestFolderEvents(t *testing.T) {
	f := &models.Folder{ID: uuid.New(), BrandID: uuid.New(), Name: "Campaigns"}
	at := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	row, err := FolderChanged(TypeFolderCreated, f, at)
	if err != nil {
		t.Fatal(err)
	}
	var created struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(row.Payload, &created); err != nil {
		t.Fatal(err)
	}
	if row.Key != f.BrandID.String() || string(created.Data["parent_id"]) != "null" || string(created.Data["name"]) != `"Campaigns"` {
		t.Fatalf("folder.created = key %s data %v", row.Key, created.Data)
	}
	row, err = FolderDeleted(f.BrandID, f.ID, at)
	if err != nil {
		t.Fatal(err)
	}
	var deleted struct {
		Type string            `json:"type"`
		Data FolderDeletedData `json:"data"`
	}
	if err := json.Unmarshal(row.Payload, &deleted); err != nil {
		t.Fatal(err)
	}
	if deleted.Type != TypeFolderDeleted || deleted.Data != (FolderDeletedData{BrandID: f.BrandID, FolderID: f.ID}) {
		t.Fatalf("folder.deleted = %+v", deleted)
	}
}
