package services

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/repositories"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

type fixture struct {
	store   *repositories.Store
	designs *DesignService
	sync    *MembershipSync
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store := repositories.NewStore(databasetest.Open(t))
	return &fixture{store: store, designs: NewDesignService(store), sync: NewMembershipSync(store)}
}

func brandEvent(t *testing.T, eventType string, data any) events.Incoming {
	t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return events.Incoming{ID: uuid.Must(uuid.NewV7()), Type: eventType, OccurredAt: time.Now().UTC(), Data: raw}
}

func (f *fixture) apply(t *testing.T, evs ...events.Incoming) {
	t.Helper()
	for _, e := range evs {
		if err := f.sync.HandleBrandEvent(context.Background(), e); err != nil {
			t.Fatalf("apply %s: %v", e.Type, err)
		}
	}
}

// brand makes a brand known the way the brands events do, with its owner
// and the given collaborators.
func (f *fixture) brand(t *testing.T, owner Caller, members map[Caller]string) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	f.apply(t, brandEvent(t, events.TypeBrandCreated, map[string]any{
		"brand_id": id, "owner_id": owner.ID, "name": "Northwind", "colors": []any{},
	}))
	for c, role := range members {
		f.apply(t, brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: id, UserID: c.ID, Role: role}))
	}
	return id
}

func (f *fixture) design(t *testing.T, caller Caller, brandID uuid.UUID, name string) *models.Design {
	t.Helper()
	d, err := f.designs.Create(context.Background(), caller, brandID, DesignInput{Name: name, Width: 1080, Height: 1080})
	if err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	return d
}

// drain returns the unpublished events, oldest first, and marks them
// published, so the next call sees only what happened in between.
func (f *fixture) drain(t *testing.T) []models.OutboxEvent {
	t.Helper()
	ctx := context.Background()
	var out []models.OutboxEvent
	err := f.store.Transaction(ctx, func(tx *repositories.Store) error {
		var err error
		if out, err = tx.Outbox.LockUnpublished(ctx, 1000); err != nil || len(out) == 0 {
			return err
		}
		ids := make([]uuid.UUID, len(out))
		for i, e := range out {
			ids[i] = e.ID
		}
		return tx.Outbox.MarkPublished(ctx, ids, time.Now().UTC())
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (f *fixture) wantEvents(t *testing.T, want ...string) []models.OutboxEvent {
	t.Helper()
	got := f.drain(t)
	types := make([]string, len(got))
	for i, e := range got {
		types[i] = e.Type
	}
	if !slices.Equal(types, want) {
		t.Fatalf("events = %v, want %v", types, want)
	}
	return got
}

func eventData(t *testing.T, e models.OutboxEvent) events.DesignData {
	t.Helper()
	var env struct {
		ID   uuid.UUID         `json:"id"`
		Type string            `json:"type"`
		Data events.DesignData `json:"data"`
	}
	if err := json.Unmarshal(e.Payload, &env); err != nil {
		t.Fatal(err)
	}
	if env.ID != e.ID || env.Type != e.Type {
		t.Fatalf("envelope %s/%s does not match the row %s/%s", env.ID, env.Type, e.ID, e.Type)
	}
	return env.Data
}

func wantErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func caller() Caller { return Caller{ID: uuid.New()} }

func TestCreateDesign(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	b := f.brand(t, ana, nil)

	d, err := f.designs.Create(ctx, ana, b, DesignInput{Name: "  Autumn post ", Width: 1080, Height: 1350})
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "Autumn post" || d.Version != 1 || d.BrandID != b || d.CreatedBy != ana.ID || d.UpdatedBy != ana.ID {
		t.Fatalf("design = %+v", d)
	}
	var doc map[string]any
	if err := json.Unmarshal(d.Document, &doc); err != nil || len(doc) != 0 {
		t.Fatalf("document = %s, want {}", d.Document)
	}
	evs := f.wantEvents(t, events.TypeDesignCreated)
	if evs[0].Key != d.ID.String() || evs[0].Topic != events.TopicDesigns {
		t.Fatalf("event key %q topic %q", evs[0].Key, evs[0].Topic)
	}
	if data := eventData(t, evs[0]); data.ID != d.ID || data.BrandID != b || data.Height != 1350 || data.Version != 1 ||
		data.CreatedBy != ana.ID || data.TemplateID != nil {
		t.Fatalf("design.created data = %+v", data)
	}
}

func TestCreateDesignFromTemplate(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	b := f.brand(t, ana, nil)
	template := uuid.Must(uuid.NewV7())

	d, err := f.designs.Create(ctx, ana, b, DesignInput{
		Name: "Autumn post", Width: 1080, Height: 1080,
		Document: json.RawMessage(`{"nodes":[]}`), TemplateID: &template,
	})
	if err != nil {
		t.Fatal(err)
	}
	if d.TemplateID == nil || *d.TemplateID != template {
		t.Fatalf("template ID = %v, want %s", d.TemplateID, template)
	}
	evs := f.wantEvents(t, events.TypeDesignCreated)
	if data := eventData(t, evs[0]); data.TemplateID == nil || *data.TemplateID != template || data.CreatedBy != ana.ID {
		t.Fatalf("design.created data = %+v", data)
	}

	// The source stays with the design through later saves.
	name := "Winter post"
	if d, err = f.designs.Update(ctx, ana, d.ID, DesignUpdate{Version: 1, Name: &name}); err != nil {
		t.Fatal(err)
	}
	evs = f.wantEvents(t, events.TypeDesignUpdated)
	if data := eventData(t, evs[0]); data.TemplateID == nil || *data.TemplateID != template {
		t.Fatalf("design.updated data = %+v", data)
	}
	list, _, err := f.designs.List(ctx, ana, b, repositories.DesignFilter{Sort: "-updated_at", Page: repositories.Page{Page: 1, PerPage: 10}})
	if err != nil || len(list) != 1 || list[0].TemplateID == nil || *list[0].TemplateID != template {
		t.Fatalf("list = %+v, %v", list, err)
	}
}

func TestDesignAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, editor, viewer, outsider := caller(), caller(), caller(), caller()
	admin := Caller{ID: uuid.New(), Admin: true}
	b := f.brand(t, owner, map[Caller]string{editor: models.RoleEditor, viewer: models.RoleViewer})
	d := f.design(t, owner, b, "Autumn post")
	unknownBrand := uuid.New()

	create := func(brandID uuid.UUID) func(Caller) error {
		return func(c Caller) error {
			_, err := f.designs.Create(ctx, c, brandID, DesignInput{Name: "New", Width: 100, Height: 100})
			return err
		}
	}
	get := func(c Caller) error { _, err := f.designs.Get(ctx, c, d.ID); return err }
	list := func(c Caller) error {
		_, _, err := f.designs.List(ctx, c, b, repositories.DesignFilter{Page: repositories.Page{Page: 1, PerPage: 10}})
		return err
	}
	rename := func(c Caller) error {
		current, err := f.store.Designs.Find(ctx, d.ID)
		if err != nil {
			return err
		}
		name := "Renamed by " + c.ID.String()[:8]
		_, err = f.designs.Update(ctx, c, d.ID, DesignUpdate{Version: current.Version, Name: &name})
		return err
	}

	tests := []struct {
		name   string
		caller Caller
		action func(Caller) error
		want   error
	}{
		{"editor creates", editor, create(b), nil},
		{"viewer cannot create", viewer, create(b), ErrForbidden},
		{"outsider cannot create", outsider, create(b), ErrBrandNotFound},
		{"admin creates in a known brand", admin, create(b), nil},
		{"admin cannot create in an unknown brand", admin, create(unknownBrand), ErrBrandNotFound},
		{"viewer reads", viewer, get, nil},
		{"viewer lists", viewer, list, nil},
		{"outsider cannot see the design exists", outsider, get, ErrDesignNotFound},
		{"outsider cannot list", outsider, list, ErrBrandNotFound},
		{"admin reads", admin, get, nil},
		{"editor saves", editor, rename, nil},
		{"admin saves", admin, rename, nil},
		{"viewer cannot save", viewer, rename, ErrForbidden},
		{"outsider cannot save", outsider, rename, ErrDesignNotFound},
		{"viewer cannot delete", viewer, func(c Caller) error { return f.designs.Delete(ctx, c, d.ID) }, ErrForbidden},
		{"outsider cannot delete", outsider, func(c Caller) error { return f.designs.Delete(ctx, c, d.ID) }, ErrDesignNotFound},
		{"missing design", owner, func(c Caller) error { _, err := f.designs.Get(ctx, c, uuid.New()); return err }, ErrDesignNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantErr(t, tt.action(tt.caller), tt.want)
		})
	}
}

func TestUpdateDesign(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben := caller(), caller()
	b := f.brand(t, ana, map[Caller]string{ben: models.RoleEditor})
	d := f.design(t, ana, b, "Autumn post")
	f.drain(t)

	doc := json.RawMessage(`{"nodes":[{"id":"a","x":10}],"background":"#ffffff"}`)
	got, err := f.designs.Update(ctx, ben, d.ID, DesignUpdate{Version: 1, Document: &doc})
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 2 || got.UpdatedBy != ben.ID || got.CreatedBy != ana.ID || got.UpdatedAt.Before(d.UpdatedAt) {
		t.Fatalf("after save: %+v", got)
	}
	evs := f.wantEvents(t, events.TypeDesignUpdated)
	if data := eventData(t, evs[0]); data.Version != 2 {
		t.Fatalf("design.updated data = %+v", data)
	}

	// The same document, as the editor would send it again, is no change.
	reordered := json.RawMessage(`{"background":"#ffffff","nodes":[{"x":10,"id":"a"}]}`)
	got, err = f.designs.Update(ctx, ana, d.ID, DesignUpdate{Version: 2, Document: &reordered})
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 2 || got.UpdatedBy != ben.ID {
		t.Fatalf("an unchanged save bumped the design: %+v", got)
	}
	f.wantEvents(t)

	// A client that last saw version 1 is refused, and nothing changes.
	name := "Stale rename"
	_, err = f.designs.Update(ctx, ana, d.ID, DesignUpdate{Version: 1, Name: &name})
	wantErr(t, err, ErrVersionConflict)
	f.wantEvents(t)

	width := 1920
	got, err = f.designs.Update(ctx, ana, d.ID, DesignUpdate{Version: 2, Width: &width})
	if err != nil || got.Version != 3 || got.Width != 1920 || got.Height != 1080 || got.Name != "Autumn post" {
		t.Fatalf("resize: %+v, %v", got, err)
	}
	f.wantEvents(t, events.TypeDesignUpdated)

	_, err = f.designs.Update(ctx, ana, uuid.New(), DesignUpdate{Version: 1, Name: &name})
	wantErr(t, err, ErrDesignNotFound)
}

func TestDeleteDesign(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	b := f.brand(t, ana, nil)
	d := f.design(t, ana, b, "Autumn post")
	f.drain(t)

	if err := f.designs.Delete(ctx, ana, d.ID); err != nil {
		t.Fatal(err)
	}
	evs := f.wantEvents(t, events.TypeDesignDeleted)
	if evs[0].Key != d.ID.String() {
		t.Fatalf("event key = %s", evs[0].Key)
	}
	_, err := f.designs.Get(ctx, ana, d.ID)
	wantErr(t, err, ErrDesignNotFound)
	wantErr(t, f.designs.Delete(ctx, ana, d.ID), ErrDesignNotFound)
	f.wantEvents(t)
}

func TestListDesigns(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	b := f.brand(t, ana, nil)
	other := f.brand(t, ana, nil)
	for _, name := range []string{"Autumn post", "banner", "100%_story", "Autumn story"} {
		f.design(t, ana, b, name)
	}
	f.design(t, ana, other, "Other brand")

	page := func(n, per int) repositories.Page { return repositories.Page{Page: n, PerPage: per} }
	tests := []struct {
		name      string
		filter    repositories.DesignFilter
		wantNames []string
		wantTotal int64
	}{
		{"by name, one brand only", repositories.DesignFilter{Sort: "name", Page: page(1, 10)},
			[]string{"100%_story", "Autumn post", "Autumn story", "banner"}, 4},
		{"search", repositories.DesignFilter{Query: "autumn", Sort: "-name", Page: page(1, 10)},
			[]string{"Autumn story", "Autumn post"}, 2},
		{"percent is literal", repositories.DesignFilter{Query: "%", Page: page(1, 10)}, []string{"100%_story"}, 1},
		{"underscore is literal", repositories.DesignFilter{Query: "_", Page: page(1, 10)}, []string{"100%_story"}, 1},
		{"oldest first, second page", repositories.DesignFilter{Sort: "created_at", Page: page(2, 3)}, []string{"Autumn story"}, 4},
		{"recently changed first by default", repositories.DesignFilter{Page: page(1, 2)}, []string{"Autumn story", "100%_story"}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, total, err := f.designs.List(ctx, ana, b, tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, d := range rows {
				names = append(names, d.Name)
				if len(d.Document) != 0 {
					t.Fatalf("a listing carried the document of %s", d.Name)
				}
			}
			if !slices.Equal(names, tt.wantNames) || total != tt.wantTotal {
				t.Fatalf("names = %q (total %d), want %q (total %d)", names, total, tt.wantNames, tt.wantTotal)
			}
		})
	}
}

func TestMembershipSync(t *testing.T) {
	ctx := context.Background()

	t.Run("roles follow the collaborator events", func(t *testing.T) {
		f := newFixture(t)
		ana, ben := caller(), caller()
		b := f.brand(t, ana, nil)
		steps := []struct {
			event events.Incoming
			want  string
		}{
			{brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: b, UserID: ben.ID, Role: models.RoleViewer}), models.RoleViewer},
			{brandEvent(t, events.TypeCollaboratorUpdated, events.CollaboratorData{BrandID: b, UserID: ben.ID, Role: models.RoleEditor}), models.RoleEditor},
			{brandEvent(t, events.TypeCollaboratorRemoved, events.CollaboratorData{BrandID: b, UserID: ben.ID, Role: models.RoleEditor}), ""},
		}
		for _, step := range steps {
			f.apply(t, step.event)
			role, err := f.store.Members.Role(ctx, b, ben.ID)
			if err != nil || role != step.want {
				t.Fatalf("after %s: role = %q, %v; want %q", step.event.Type, role, err, step.want)
			}
		}
		if role, _ := f.store.Members.Role(ctx, b, ana.ID); role != models.RoleOwner {
			t.Fatalf("owner role = %q", role)
		}
	})

	t.Run("a redelivered event is ignored", func(t *testing.T) {
		f := newFixture(t)
		ana, ben := caller(), caller()
		b := f.brand(t, ana, nil)
		added := brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: b, UserID: ben.ID, Role: models.RoleEditor})
		removed := brandEvent(t, events.TypeCollaboratorRemoved, events.CollaboratorData{BrandID: b, UserID: ben.ID, Role: models.RoleEditor})
		f.apply(t, added, removed, added)
		// Applied again, the old event would give ben his access back.
		if role, err := f.store.Members.Role(ctx, b, ben.ID); err != nil || role != "" {
			t.Fatalf("redelivery restored the membership: role %q, %v", role, err)
		}
		_, err := f.designs.Create(ctx, ben, b, DesignInput{Name: "Sneaky", Width: 10, Height: 10})
		wantErr(t, err, ErrBrandNotFound)
	})

	t.Run("malformed events are rejected and not recorded", func(t *testing.T) {
		f := newFixture(t)
		b := f.brand(t, caller(), nil)
		for _, e := range []events.Incoming{
			brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: b, UserID: uuid.New(), Role: "admin"}),
			brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: b, Role: models.RoleEditor}),
			brandEvent(t, events.TypeBrandCreated, map[string]any{"brand_id": uuid.New()}),
			brandEvent(t, events.TypeBrandDeleted, map[string]any{}),
		} {
			if err := f.sync.HandleBrandEvent(ctx, e); !errors.Is(err, events.ErrMalformed) {
				t.Fatalf("%s: err = %v, want ErrMalformed", e.Type, err)
			}
			if fresh, err := f.store.Processed.Record(ctx, e.ID, time.Now().UTC()); err != nil || !fresh {
				t.Fatalf("%s was recorded as processed (%v)", e.Type, err)
			}
		}
	})

	t.Run("other event types are skipped", func(t *testing.T) {
		f := newFixture(t)
		f.apply(t, brandEvent(t, "brand.updated", map[string]any{"brand_id": uuid.New()}))
	})
}

func TestBrandDeletionCascades(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben := caller(), caller()
	b := f.brand(t, ana, map[Caller]string{ben: models.RoleEditor})
	kept := f.brand(t, ana, map[Caller]string{ben: models.RoleViewer})
	first := f.design(t, ana, b, "Autumn post")
	second := f.design(t, ben, b, "Winter post")
	survivor := f.design(t, ana, kept, "Spring post")
	f.drain(t)

	deleted := brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: b})
	f.apply(t, deleted)

	evs := f.wantEvents(t, events.TypeDesignDeleted, events.TypeDesignDeleted)
	var ids []uuid.UUID
	for _, e := range evs {
		data := eventData(t, e)
		if data.BrandID != b || e.Key != data.ID.String() || data.Name == "" {
			t.Fatalf("design.deleted data = %+v (key %s)", data, e.Key)
		}
		ids = append(ids, data.ID)
	}
	if !slices.Contains(ids, first.ID) || !slices.Contains(ids, second.ID) {
		t.Fatalf("deleted designs = %v", ids)
	}
	for _, id := range []uuid.UUID{first.ID, second.ID} {
		if _, err := f.store.Designs.Find(ctx, id); !errors.Is(err, repositories.ErrNotFound) {
			t.Fatalf("design %s survived: %v", id, err)
		}
	}
	for _, c := range []Caller{ana, ben} {
		if role, err := f.store.Members.Role(ctx, b, c.ID); err != nil || role != "" {
			t.Fatalf("membership survived: %q, %v", role, err)
		}
	}
	// The brand is unknown now, even to an administrator.
	_, err := f.designs.Create(ctx, Caller{ID: uuid.New(), Admin: true}, b, DesignInput{Name: "Late", Width: 10, Height: 10})
	wantErr(t, err, ErrBrandNotFound)

	if _, err := f.designs.Get(ctx, ben, survivor.ID); err != nil {
		t.Fatalf("design of another brand: %v", err)
	}

	// A redelivery changes nothing and announces nothing.
	f.apply(t, deleted)
	f.wantEvents(t)
}
