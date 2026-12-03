package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
)

func (f *fixture) versions(t *testing.T, c Caller, projectID uuid.UUID) []models.ProjectVersion {
	t.Helper()
	vs, total, err := f.projects.ListVersions(context.Background(), c, projectID, repositories.Page{Page: 1, PerPage: 100})
	if err != nil {
		t.Fatal(err)
	}
	if int(total) != len(vs) {
		t.Fatalf("total %d, got %d rows", total, len(vs))
	}
	return vs
}

func (f *fixture) saveTimeline(t *testing.T, c Caller, p *models.Project, doc string) *models.Project {
	t.Helper()
	raw := json.RawMessage(doc)
	got, err := f.projects.Update(context.Background(), c, p.ID, ProjectUpdate{Version: p.Version, Document: &raw})
	if err != nil {
		t.Fatalf("save %s: %v", doc, err)
	}
	return got
}

func TestProjectVersions(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben, vic, outsider := caller(), caller(), caller(), caller()
	b := f.brand(t, ana, map[Caller]string{ben: models.RoleEditor, vic: models.RoleViewer})
	f.addMedia(t, video(b, sampleClip, "roast.mp4", 20000))
	p := f.project(t, ana, b, "Autumn reel")

	vs := f.versions(t, ana, p.ID)
	if len(vs) != 1 || vs[0].Version != 1 || vs[0].SavedBy != ana.ID || vs[0].RestoredFrom != nil || vs[0].FPS != DefaultFPS {
		t.Fatalf("after create: %+v", vs)
	}

	// Ana's saves close together share the version she started.
	p = f.saveTimeline(t, ana, p, timelineOf(2000))
	p = f.saveTimeline(t, ana, p, timelineOf(4000))
	vs = f.versions(t, ana, p.ID)
	if len(vs) != 1 || vs[0].Version != 3 || vs[0].Duration != 4000 || !vs[0].SavedAt.After(vs[0].CreatedAt) {
		t.Fatalf("after Ana's saves: %+v", vs)
	}
	first := vs[0].ID

	// Ben's save starts a version of his own, then extends it.
	p = f.saveTimeline(t, ben, p, timelineOf(6000))
	width, height, fps := 1080, 1920, 60
	p, err := f.projects.Update(ctx, ben, p.ID, ProjectUpdate{Version: p.Version, Width: &width, Height: &height, FPS: &fps})
	if err != nil {
		t.Fatal(err)
	}
	vs = f.versions(t, vic, p.ID)
	if len(vs) != 2 || vs[0].SavedBy != ben.ID || vs[0].Version != 5 || vs[0].Width != 1080 || vs[0].FPS != 60 ||
		vs[0].Duration != 6000 || vs[1].ID != first {
		t.Fatalf("after Ben's saves: %+v", vs)
	}
	f.drain(t)

	// Any member may open a version; it holds the state as last saved.
	v, err := f.projects.GetVersion(ctx, vic, p.ID, first)
	if err != nil {
		t.Fatal(err)
	}
	if same, _ := sameJSON(v.Document, json.RawMessage(timelineOf(4000))); !same || v.Width != 1920 || v.Height != 1080 || v.FPS != DefaultFPS {
		t.Fatalf("version: %+v %s", v, v.Document)
	}

	// Restoring brings back the frame, frame rate and timeline as a new
	// version; the name stays.
	name := "Autumn reel, vertical"
	if p, err = f.projects.Update(ctx, ben, p.ID, ProjectUpdate{Version: p.Version, Name: &name}); err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	_, err = f.projects.Restore(ctx, ana, p.ID, first, p.Version-1)
	wantErr(t, err, ErrVersionConflict)
	got, err := f.projects.Restore(ctx, ana, p.ID, first, p.Version)
	if err != nil {
		t.Fatal(err)
	}
	if same, _ := sameJSON(got.Document, json.RawMessage(timelineOf(4000))); !same || got.Width != 1920 || got.Height != 1080 ||
		got.FPS != DefaultFPS || got.Duration != 4000 || got.Version != p.Version+1 || got.Name != name || got.UpdatedBy != ana.ID {
		t.Fatalf("after restore: %+v %s", got, got.Document)
	}
	evs := f.wantEvents(t, events.TypeProjectUpdated)
	if data := eventData(t, evs[0]); data.Version != got.Version || data.Duration != 4000 {
		t.Fatalf("project.updated data = %+v", data)
	}
	vs = f.versions(t, ana, p.ID)
	if len(vs) != 3 || vs[0].RestoredFrom == nil || *vs[0].RestoredFrom != 3 || vs[0].Version != got.Version {
		t.Fatalf("after restore: %+v", vs)
	}

	// Restoring the state the project is in changes nothing.
	again, err := f.projects.Restore(ctx, ana, p.ID, vs[0].ID, got.Version)
	if err != nil || again.Version != got.Version {
		t.Fatalf("restore of the current state: %+v, %v", again, err)
	}
	f.wantEvents(t)

	// A save right after a restore starts a new version, so the restore
	// stays visible.
	p = f.saveTimeline(t, ana, got, timelineOf(8000))
	if vs = f.versions(t, ana, p.ID); len(vs) != 4 {
		t.Fatalf("after a save following the restore: %d versions", len(vs))
	}
	f.drain(t)

	// A version whose clips use a file deleted since cannot come back, and
	// the refusal changes nothing.
	f.applyMedia(t, brandEvent(t, events.TypeResourceRemoved, events.ResourceRemovedData{BrandID: b, ResourceID: sampleClip}))
	_, err = f.projects.Restore(ctx, ana, p.ID, first, p.Version)
	var de *DocumentError
	if !errors.As(err, &de) || de.Fields["document.tracks[0].items[0].resource_id"] == "" {
		t.Fatalf("restore with a deleted file: %v", err)
	}
	if stored, _ := f.store.Projects.Find(ctx, p.ID); stored.Version != p.Version || stored.Duration != 8000 {
		t.Fatalf("a refused restore changed the project: %+v", stored)
	}
	if vs = f.versions(t, ana, p.ID); len(vs) != 4 {
		t.Fatalf("a refused restore changed the history: %d versions", len(vs))
	}
	f.wantEvents(t)

	// Access.
	_, err = f.projects.Restore(ctx, vic, p.ID, first, p.Version)
	wantErr(t, err, ErrForbidden)
	_, _, err = f.projects.ListVersions(ctx, outsider, p.ID, repositories.Page{Page: 1, PerPage: 20})
	wantErr(t, err, ErrProjectNotFound)
	_, err = f.projects.GetVersion(ctx, outsider, p.ID, first)
	wantErr(t, err, ErrProjectNotFound)
	_, err = f.projects.Restore(ctx, outsider, p.ID, first, p.Version)
	wantErr(t, err, ErrProjectNotFound)
	_, err = f.projects.GetVersion(ctx, ana, p.ID, uuid.New())
	wantErr(t, err, ErrVersionNotFound)
	_, err = f.projects.Restore(ctx, ana, p.ID, uuid.New(), p.Version)
	wantErr(t, err, ErrVersionNotFound)

	// A version belongs to its project only.
	other := f.project(t, ana, b, "Winter reel")
	_, err = f.projects.GetVersion(ctx, ana, other.ID, first)
	wantErr(t, err, ErrVersionNotFound)
	_, err = f.projects.Restore(ctx, ana, other.ID, first, other.Version)
	wantErr(t, err, ErrVersionNotFound)

	// Deleting the project deletes its history.
	if err := f.projects.Delete(ctx, ana, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Versions.Find(ctx, p.ID, first); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("version after delete: %v", err)
	}
}

func TestProjectVersionBaselineAndPrune(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben := caller(), caller()
	b := f.brand(t, ana, map[Caller]string{ben: models.RoleEditor})
	f.addMedia(t, video(b, sampleClip, "roast.mp4", 20000))
	p := f.project(t, ana, b, "Autumn reel")
	p = f.saveTimeline(t, ana, p, timelineOf(1000))

	// A project saved before the history existed has no versions. Its next
	// save records the state it had first, so that state can come back.
	if err := f.store.Transaction(ctx, func(tx *repositories.Store) error {
		return tx.Versions.Prune(ctx, p.ID, 0)
	}); err != nil {
		t.Fatal(err)
	}
	p = f.saveTimeline(t, ana, p, timelineOf(2000))
	vs := f.versions(t, ana, p.ID)
	if len(vs) != 2 || vs[1].Version != 2 || vs[0].Version != 3 || vs[1].Duration != 1000 {
		t.Fatalf("after a save without history: %+v", vs)
	}
	if v, err := f.projects.GetVersion(ctx, ana, p.ID, vs[1].ID); err != nil {
		t.Fatal(err)
	} else if same, _ := sameJSON(v.Document, json.RawMessage(timelineOf(1000))); !same {
		t.Fatalf("baseline: %s", v.Document)
	}

	// Alternating people make a version per save, and only the newest
	// MaxVersions are kept.
	people := []Caller{ben, ana}
	for i := 0; i < MaxVersions; i++ {
		p = f.saveTimeline(t, people[i%2], p, timelineOf(3000+i))
	}
	vs = f.versions(t, ana, p.ID)
	if len(vs) != MaxVersions || vs[0].Version != p.Version || vs[MaxVersions-1].Version != p.Version-MaxVersions+1 {
		t.Fatalf("after %d saves: %d versions, newest %d, oldest %d", MaxVersions, len(vs), vs[0].Version, vs[len(vs)-1].Version)
	}
}
