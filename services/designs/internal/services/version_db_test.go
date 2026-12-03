package services

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/repositories"
)

func (f *fixture) versions(t *testing.T, c Caller, designID uuid.UUID) []models.DesignVersion {
	t.Helper()
	vs, total, err := f.designs.ListVersions(context.Background(), c, designID, repositories.Page{Page: 1, PerPage: 100})
	if err != nil {
		t.Fatal(err)
	}
	if int(total) != len(vs) {
		t.Fatalf("total %d, got %d rows", total, len(vs))
	}
	return vs
}

func (f *fixture) saveDoc(t *testing.T, c Caller, d *models.Design, doc string) *models.Design {
	t.Helper()
	raw := json.RawMessage(doc)
	got, err := f.designs.Update(context.Background(), c, d.ID, DesignUpdate{Version: d.Version, Document: &raw})
	if err != nil {
		t.Fatalf("save %s: %v", doc, err)
	}
	return got
}

func TestDesignVersions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben, vic, outsider := caller(), caller(), caller(), caller()
	b := f.brand(t, ana, map[Caller]string{ben: models.RoleEditor, vic: models.RoleViewer})
	d := f.design(t, ana, b, "Autumn post")

	vs := f.versions(t, ana, d.ID)
	if len(vs) != 1 || vs[0].Version != 1 || vs[0].SavedBy != ana.ID || vs[0].RestoredFrom != nil {
		t.Fatalf("after create: %+v", vs)
	}

	// Ana's saves close together share the version she started.
	d = f.saveDoc(t, ana, d, `{"step":1}`)
	d = f.saveDoc(t, ana, d, `{"step":2}`)
	vs = f.versions(t, ana, d.ID)
	if len(vs) != 1 || vs[0].Version != 3 || !vs[0].SavedAt.After(vs[0].CreatedAt) {
		t.Fatalf("after Ana's saves: %+v", vs)
	}
	first := vs[0].ID

	// Ben's save starts a version of his own, then extends it.
	d = f.saveDoc(t, ben, d, `{"step":3}`)
	width := 1920
	d, err := f.designs.Update(ctx, ben, d.ID, DesignUpdate{Version: d.Version, Width: &width})
	if err != nil {
		t.Fatal(err)
	}
	vs = f.versions(t, vic, d.ID)
	if len(vs) != 2 || vs[0].SavedBy != ben.ID || vs[0].Version != 5 || vs[0].Width != 1920 || vs[1].ID != first {
		t.Fatalf("after Ben's saves: %+v", vs)
	}
	f.drain(t)

	// Any member may open a version; it holds the state as last saved.
	v, err := f.designs.GetVersion(ctx, vic, d.ID, first)
	if err != nil {
		t.Fatal(err)
	}
	if same, _ := sameJSON(v.Document, json.RawMessage(`{"step":2}`)); !same || v.Width != 1080 {
		t.Fatalf("version: %+v %s", v, v.Document)
	}

	// Restoring brings back the size and document as a new version.
	name := "Autumn post, wide"
	if d, err = f.designs.Update(ctx, ben, d.ID, DesignUpdate{Version: d.Version, Name: &name}); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	_, err = f.designs.Restore(ctx, ana, d.ID, first, d.Version-1)
	wantErr(t, err, ErrVersionConflict)
	got, err := f.designs.Restore(ctx, ana, d.ID, first, d.Version)
	if err != nil {
		t.Fatal(err)
	}
	if same, _ := sameJSON(got.Document, json.RawMessage(`{"step":2}`)); !same || got.Width != 1080 || got.Version != d.Version+1 || got.Name != name || got.UpdatedBy != ana.ID {
		t.Fatalf("after restore: %+v %s", got, got.Document)
	}
	evs := f.wantEvents(t, events.TypeDesignUpdated)
	if data := eventData(t, evs[0]); data.Version != got.Version {
		t.Fatalf("design.updated data = %+v", data)
	}
	vs = f.versions(t, ana, d.ID)
	if len(vs) != 3 || vs[0].RestoredFrom == nil || *vs[0].RestoredFrom != 3 || vs[0].Version != got.Version {
		t.Fatalf("after restore: %+v", vs)
	}

	// Restoring the state the design is in changes nothing.
	again, err := f.designs.Restore(ctx, ana, d.ID, vs[0].ID, got.Version)
	if err != nil || again.Version != got.Version {
		t.Fatalf("restore of the current state: %+v, %v", again, err)
	}
	f.wantEvents(t)

	// A save right after a restore starts a new version, so the restore
	// stays visible.
	d = f.saveDoc(t, ana, got, `{"step":4}`)
	if vs = f.versions(t, ana, d.ID); len(vs) != 4 {
		t.Fatalf("after a save following the restore: %d versions", len(vs))
	}

	// Access.
	_, err = f.designs.Restore(ctx, vic, d.ID, first, d.Version)
	wantErr(t, err, ErrForbidden)
	_, _, err = f.designs.ListVersions(ctx, outsider, d.ID, repositories.Page{Page: 1, PerPage: 20})
	wantErr(t, err, ErrDesignNotFound)
	_, err = f.designs.GetVersion(ctx, outsider, d.ID, first)
	wantErr(t, err, ErrDesignNotFound)
	_, err = f.designs.Restore(ctx, outsider, d.ID, first, d.Version)
	wantErr(t, err, ErrDesignNotFound)
	_, err = f.designs.GetVersion(ctx, ana, d.ID, uuid.New())
	wantErr(t, err, ErrVersionNotFound)
	_, err = f.designs.Restore(ctx, ana, d.ID, uuid.New(), d.Version)
	wantErr(t, err, ErrVersionNotFound)

	// A version belongs to its design only.
	other := f.design(t, ana, b, "Winter post")
	_, err = f.designs.GetVersion(ctx, ana, other.ID, first)
	wantErr(t, err, ErrVersionNotFound)
	_, err = f.designs.Restore(ctx, ana, other.ID, first, other.Version)
	wantErr(t, err, ErrVersionNotFound)

	// Deleting the design deletes its history.
	if err := f.designs.Delete(ctx, ana, d.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Versions.Find(ctx, d.ID, first); err != repositories.ErrNotFound {
		t.Fatalf("version after delete: %v", err)
	}
}

func TestVersionBaselineAndPrune(t *testing.T) {
	db := databasetest.Open(t)
	store := repositories.NewStore(db)
	f := &fixture{store: store, designs: NewDesignService(store), sync: NewMembershipSync(store)}
	ana, ben := caller(), caller()
	b := f.brand(t, ana, map[Caller]string{ben: models.RoleEditor})
	d := f.design(t, ana, b, "Autumn post")
	d = f.saveDoc(t, ana, d, `{"step":1}`)

	// A design saved before the history existed has no versions. Its next
	// save records the state it had first, so that state can come back.
	if err := db.Exec("DELETE FROM design_versions WHERE design_id = ?", d.ID).Error; err != nil {
		t.Fatal(err)
	}
	d = f.saveDoc(t, ana, d, `{"step":2}`)
	vs := f.versions(t, ana, d.ID)
	if len(vs) != 2 || vs[1].Version != 2 || vs[0].Version != 3 {
		t.Fatalf("after a save without history: %+v", vs)
	}
	if v, err := f.designs.GetVersion(context.Background(), ana, d.ID, vs[1].ID); err != nil || string(v.Document) != `{"step": 1}` {
		t.Fatalf("baseline: %+v, %v", v, err)
	}

	// Alternating people make a version per save, and only the newest
	// MaxVersions are kept.
	people := []Caller{ben, ana}
	for i := 0; i < MaxVersions; i++ {
		d = f.saveDoc(t, people[i%2], d, `{"n":`+string(rune('0'+i%10))+`,"i":"`+uuid.NewString()+`"}`)
	}
	vs = f.versions(t, ana, d.ID)
	if len(vs) != MaxVersions || vs[0].Version != d.Version || vs[MaxVersions-1].Version != d.Version-MaxVersions+1 {
		t.Fatalf("after %d saves: %d versions, newest %d, oldest %d", MaxVersions, len(vs), vs[0].Version, vs[len(vs)-1].Version)
	}
}
