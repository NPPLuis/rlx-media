package services

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

type fixture struct {
	store    *repositories.Store
	projects *ProjectService
	sync     *MembershipSync
	media    *MediaSync
	library  *MediaService
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store := repositories.NewStore(databasetest.Open(t))
	return &fixture{
		store:    store,
		projects: NewProjectService(store),
		sync:     NewMembershipSync(store),
		media:    NewMediaSync(store),
		library:  NewMediaService(store),
	}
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

// sampleClip is the file timelineOf uses.
var sampleClip = uuid.MustParse("01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77")

// addMedia announces a file of the brand the way the brands service does.
func (f *fixture) addMedia(t *testing.T, data events.ResourceData) {
	t.Helper()
	if err := f.media.HandleBrandEvent(context.Background(), brandEvent(t, events.TypeResourceAdded, data)); err != nil {
		t.Fatalf("add %s: %v", data.Name, err)
	}
}

// video is a probed video file with picture and sound.
func video(brandID, id uuid.UUID, name string, durationMS int64) events.ResourceData {
	return events.ResourceData{
		BrandID: brandID, ResourceID: id, Name: name, ContentType: "video/mp4", SizeBytes: 2 << 20,
		DurationMS: &durationMS, Width: ptr(1920), Height: ptr(1080), HasVideo: ptr(true), HasAudio: ptr(true), HasThumbnail: true,
	}
}

func (f *fixture) project(t *testing.T, caller Caller, brandID uuid.UUID, name string) *models.Project {
	t.Helper()
	d, err := f.projects.Create(context.Background(), caller, brandID, ProjectInput{Name: name, Width: 1920, Height: 1080})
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

func eventData(t *testing.T, e models.OutboxEvent) events.ProjectData {
	t.Helper()
	var env struct {
		ID   uuid.UUID          `json:"id"`
		Type string             `json:"type"`
		Data events.ProjectData `json:"data"`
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

func TestCreateProject(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	b := f.brand(t, ana, nil)

	d, err := f.projects.Create(ctx, ana, b, ProjectInput{Name: "  Autumn post ", Width: 1080, Height: 1350})
	if err != nil {
		t.Fatal(err)
	}
	if d.Name != "Autumn post" || d.Version != 1 || d.BrandID != b || d.CreatedBy != ana.ID || d.UpdatedBy != ana.ID {
		t.Fatalf("project = %+v", d)
	}
	if d.FPS != DefaultFPS || d.Duration != 0 {
		t.Fatalf("fps %d, duration %d", d.FPS, d.Duration)
	}
	if same, err := sameJSON(d.Document, json.RawMessage(`{"tracks":[]}`)); err != nil || !same {
		t.Fatalf("document = %s, want an empty timeline", d.Document)
	}
	evs := f.wantEvents(t, events.TypeProjectCreated)
	if evs[0].Key != d.ID.String() || evs[0].Topic != events.TopicProjects {
		t.Fatalf("event key %q topic %q", evs[0].Key, evs[0].Topic)
	}
	if data := eventData(t, evs[0]); data.ID != d.ID || data.BrandID != b || data.Height != 1350 || data.Version != 1 ||
		data.CreatedBy != ana.ID || data.FPS != DefaultFPS {
		t.Fatalf("project.created data = %+v", data)
	}
}

func TestProjectAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, editor, viewer, outsider := caller(), caller(), caller(), caller()
	admin := Caller{ID: uuid.New(), Admin: true}
	b := f.brand(t, owner, map[Caller]string{editor: models.RoleEditor, viewer: models.RoleViewer})
	d := f.project(t, owner, b, "Autumn post")
	unknownBrand := uuid.New()

	create := func(brandID uuid.UUID) func(Caller) error {
		return func(c Caller) error {
			_, err := f.projects.Create(ctx, c, brandID, ProjectInput{Name: "New", Width: 1920, Height: 1080})
			return err
		}
	}
	get := func(c Caller) error { _, err := f.projects.Get(ctx, c, d.ID); return err }
	list := func(c Caller) error {
		_, _, err := f.projects.List(ctx, c, b, repositories.ProjectFilter{Page: repositories.Page{Page: 1, PerPage: 10}})
		return err
	}
	rename := func(c Caller) error {
		current, err := f.store.Projects.Find(ctx, d.ID)
		if err != nil {
			return err
		}
		name := "Renamed by " + c.ID.String()[:8]
		_, err = f.projects.Update(ctx, c, d.ID, ProjectUpdate{Version: current.Version, Name: &name})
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
		{"outsider cannot see the project exists", outsider, get, ErrProjectNotFound},
		{"outsider cannot list", outsider, list, ErrBrandNotFound},
		{"admin reads", admin, get, nil},
		{"editor saves", editor, rename, nil},
		{"admin saves", admin, rename, nil},
		{"viewer cannot save", viewer, rename, ErrForbidden},
		{"outsider cannot save", outsider, rename, ErrProjectNotFound},
		{"viewer cannot delete", viewer, func(c Caller) error { return f.projects.Delete(ctx, c, d.ID) }, ErrForbidden},
		{"outsider cannot delete", outsider, func(c Caller) error { return f.projects.Delete(ctx, c, d.ID) }, ErrProjectNotFound},
		{"missing project", owner, func(c Caller) error { _, err := f.projects.Get(ctx, c, uuid.New()); return err }, ErrProjectNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantErr(t, tt.action(tt.caller), tt.want)
		})
	}
}

func TestUpdateProject(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben := caller(), caller()
	b := f.brand(t, ana, map[Caller]string{ben: models.RoleEditor})
	d := f.project(t, ana, b, "Autumn post")
	f.addMedia(t, video(b, sampleClip, "roast.mp4", 20000))
	f.drain(t)

	doc := json.RawMessage(timelineOf(4000))
	got, err := f.projects.Update(ctx, ben, d.ID, ProjectUpdate{Version: 1, Document: &doc})
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 2 || got.UpdatedBy != ben.ID || got.CreatedBy != ana.ID || got.UpdatedAt.Before(d.UpdatedAt) {
		t.Fatalf("after save: %+v", got)
	}
	evs := f.wantEvents(t, events.TypeProjectUpdated)
	if got.Duration != 4000 {
		t.Fatalf("duration = %d", got.Duration)
	}
	if data := eventData(t, evs[0]); data.Version != 2 || data.Duration != 4000 {
		t.Fatalf("project.updated data = %+v", data)
	}

	// The same document, as the editor would send it again, is no change.
	reordered := json.RawMessage(`{"tracks":[{"items":[{"end":4000,"start":0,"media":"video","resource_id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77","type":"clip","id":"a"}],"name":"Main","kind":"video","id":"main"}]}`)
	got, err = f.projects.Update(ctx, ana, d.ID, ProjectUpdate{Version: 2, Document: &reordered})
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != 2 || got.UpdatedBy != ben.ID {
		t.Fatalf("an unchanged save bumped the project: %+v", got)
	}
	f.wantEvents(t)

	// A client that last saw version 1 is refused, and nothing changes.
	name := "Stale rename"
	_, err = f.projects.Update(ctx, ana, d.ID, ProjectUpdate{Version: 1, Name: &name})
	wantErr(t, err, ErrVersionConflict)
	f.wantEvents(t)

	width := 1280
	got, err = f.projects.Update(ctx, ana, d.ID, ProjectUpdate{Version: 2, Width: &width})
	if err != nil || got.Version != 3 || got.Width != 1280 || got.Height != 1080 || got.Name != "Autumn post" || got.Duration != 4000 {
		t.Fatalf("resize: %+v, %v", got, err)
	}
	f.wantEvents(t, events.TypeProjectUpdated)

	// A timeline that breaks the rules is refused before anything is read.
	bad := json.RawMessage(`{"tracks":[{"id":"main","kind":"video","name":"Main","items":[{"id":"a","type":"clip","resource_id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77","media":"video","start":3000,"end":2000}]}]}`)
	_, err = f.projects.Update(ctx, ana, d.ID, ProjectUpdate{Version: 3, Document: &bad})
	var invalid *DocumentError
	if !errors.As(err, &invalid) || invalid.Fields["document.tracks[0].items[0].end"] != "must be after start" {
		t.Fatalf("err = %v", err)
	}
	if stored, _ := f.store.Projects.Find(ctx, d.ID); stored.Version != 3 || stored.Duration != 4000 {
		t.Fatalf("a refused save changed the project: %+v", stored)
	}
	f.wantEvents(t)

	// Emptying the timeline brings the length back to zero.
	empty := json.RawMessage(`{"tracks":[]}`)
	if got, err = f.projects.Update(ctx, ana, d.ID, ProjectUpdate{Version: 3, Document: &empty}); err != nil || got.Duration != 0 || got.Version != 4 {
		t.Fatalf("empty: %+v, %v", got, err)
	}
	f.wantEvents(t, events.TypeProjectUpdated)

	_, err = f.projects.Update(ctx, ana, uuid.New(), ProjectUpdate{Version: 1, Name: &name})
	wantErr(t, err, ErrProjectNotFound)
}

func TestCreateProjectWithTimeline(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	b := f.brand(t, ana, nil)
	f.addMedia(t, video(b, sampleClip, "roast.mp4", 20000))

	p, err := f.projects.Create(ctx, ana, b, ProjectInput{Name: "Reel", Width: 1080, Height: 1920, FPS: 60, Document: json.RawMessage(timelineOf(12500))})
	if err != nil || p.Duration != 12500 || p.FPS != 60 {
		t.Fatalf("create: %+v, %v", p, err)
	}

	_, err = f.projects.Create(ctx, ana, b, ProjectInput{Name: "Broken", Width: 1080, Height: 1920, Document: json.RawMessage(`{"tracks":[{"id":"x","kind":"video","name":"X","items":[{"id":"x","type":"text"}]}]}`)})
	var invalid *DocumentError
	if !errors.As(err, &invalid) || len(invalid.Fields) == 0 {
		t.Fatalf("err = %v", err)
	}
	f.wantEvents(t, events.TypeProjectCreated)

	list, total, err := f.projects.List(ctx, ana, b, repositories.ProjectFilter{Sort: "-duration", Page: repositories.Page{Page: 1, PerPage: 10}})
	if err != nil || total != 1 || list[0].Duration != 12500 || list[0].FPS != 60 {
		t.Fatalf("list = %+v (%d), %v", list, total, err)
	}
}

// timelineOf is a timeline with one video clip ending at end.
func timelineOf(end int) string {
	return `{"tracks":[{"id":"main","kind":"video","name":"Main","items":[{"id":"a","type":"clip","resource_id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77","media":"video","start":0,"end":` + strconv.Itoa(end) + `}]}]}`
}

func TestDeleteProject(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	b := f.brand(t, ana, nil)
	d := f.project(t, ana, b, "Autumn post")
	f.drain(t)

	if err := f.projects.Delete(ctx, ana, d.ID); err != nil {
		t.Fatal(err)
	}
	evs := f.wantEvents(t, events.TypeProjectDeleted)
	if evs[0].Key != d.ID.String() {
		t.Fatalf("event key = %s", evs[0].Key)
	}
	_, err := f.projects.Get(ctx, ana, d.ID)
	wantErr(t, err, ErrProjectNotFound)
	wantErr(t, f.projects.Delete(ctx, ana, d.ID), ErrProjectNotFound)
	f.wantEvents(t)
}

func TestListProjects(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	b := f.brand(t, ana, nil)
	other := f.brand(t, ana, nil)
	for _, name := range []string{"Autumn post", "banner", "100%_story", "Autumn story"} {
		f.project(t, ana, b, name)
	}
	f.project(t, ana, other, "Other brand")

	page := func(n, per int) repositories.Page { return repositories.Page{Page: n, PerPage: per} }
	tests := []struct {
		name      string
		filter    repositories.ProjectFilter
		wantNames []string
		wantTotal int64
	}{
		{"by name, one brand only", repositories.ProjectFilter{Sort: "name", Page: page(1, 10)},
			[]string{"100%_story", "Autumn post", "Autumn story", "banner"}, 4},
		{"search", repositories.ProjectFilter{Query: "autumn", Sort: "-name", Page: page(1, 10)},
			[]string{"Autumn story", "Autumn post"}, 2},
		{"percent is literal", repositories.ProjectFilter{Query: "%", Page: page(1, 10)}, []string{"100%_story"}, 1},
		{"underscore is literal", repositories.ProjectFilter{Query: "_", Page: page(1, 10)}, []string{"100%_story"}, 1},
		{"oldest first, second page", repositories.ProjectFilter{Sort: "created_at", Page: page(2, 3)}, []string{"Autumn story"}, 4},
		{"recently changed first by default", repositories.ProjectFilter{Page: page(1, 2)}, []string{"Autumn story", "100%_story"}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rows, total, err := f.projects.List(ctx, ana, b, tt.filter)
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
		_, err := f.projects.Create(ctx, ben, b, ProjectInput{Name: "Sneaky", Width: 1920, Height: 1080})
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
			if fresh, err := f.store.Processed.Record(ctx, events.GroupMembers, e.ID, time.Now().UTC()); err != nil || !fresh {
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
	first := f.project(t, ana, b, "Autumn post")
	second := f.project(t, ben, b, "Winter post")
	survivor := f.project(t, ana, kept, "Spring post")
	f.drain(t)

	deleted := brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: b})
	f.apply(t, deleted)

	evs := f.wantEvents(t, events.TypeProjectDeleted, events.TypeProjectDeleted)
	var ids []uuid.UUID
	for _, e := range evs {
		data := eventData(t, e)
		if data.BrandID != b || e.Key != data.ID.String() || data.Name == "" {
			t.Fatalf("project.deleted data = %+v (key %s)", data, e.Key)
		}
		ids = append(ids, data.ID)
	}
	if !slices.Contains(ids, first.ID) || !slices.Contains(ids, second.ID) {
		t.Fatalf("deleted projects = %v", ids)
	}
	for _, id := range []uuid.UUID{first.ID, second.ID} {
		if _, err := f.store.Projects.Find(ctx, id); !errors.Is(err, repositories.ErrNotFound) {
			t.Fatalf("project %s survived: %v", id, err)
		}
	}
	for _, c := range []Caller{ana, ben} {
		if role, err := f.store.Members.Role(ctx, b, c.ID); err != nil || role != "" {
			t.Fatalf("membership survived: %q, %v", role, err)
		}
	}
	// The brand is unknown now, even to an administrator.
	_, err := f.projects.Create(ctx, Caller{ID: uuid.New(), Admin: true}, b, ProjectInput{Name: "Late", Width: 1920, Height: 1080})
	wantErr(t, err, ErrBrandNotFound)

	if _, err := f.projects.Get(ctx, ben, survivor.ID); err != nil {
		t.Fatalf("project of another brand: %v", err)
	}

	// A redelivery changes nothing and announces nothing.
	f.apply(t, deleted)
	f.wantEvents(t)
}
