package services

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/render"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/storage"
)

// fakeRenderer stands in for FFmpeg. run decides what a render does; by
// default it writes a small output file.
type fakeRenderer struct {
	jobs []render.Job
	run  func(ctx context.Context, job render.Job, progress func(int64)) error
}

func (r *fakeRenderer) Render(ctx context.Context, job render.Job, progress func(int64)) error {
	r.jobs = append(r.jobs, job)
	if r.run != nil {
		return r.run(ctx, job, progress)
	}
	progress(job.Duration / 2)
	return os.WriteFile(filepath.Join(job.Dir, job.Output), []byte("mp4 bytes"), 0o600)
}

type exportFixture struct {
	*fixture
	files    *storage.Exports
	queue    *Queue
	exports  *ExportService
	renderer *fakeRenderer
	worker   *ExportWorker
	ana      Caller
	brand    uuid.UUID
	clip     uuid.UUID
	music    uuid.UUID
}

func newExportFixture(t *testing.T, members map[Caller]string) *exportFixture {
	t.Helper()
	f := &exportFixture{fixture: newFixture(t), queue: NewQueue(), renderer: &fakeRenderer{}, ana: caller()}
	var err error
	if f.files, err = storage.New(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	f.exports = NewExportService(f.store, f.files, f.queue)
	fonts := render.Fonts{Regular: "/fonts/Geist-Regular.ttf", SemiBold: "/fonts/Geist-SemiBold.ttf"}
	f.worker = NewExportWorker(f.store, f.files, f.renderer, fonts, f.queue, time.Minute)
	f.brand = f.fixture.brand(t, f.ana, members)
	f.clip, f.music = uuid.New(), uuid.New()
	f.addMedia(t, video(f.brand, f.clip, "roast.mp4", 10000))
	silent := audioFile(f.brand, f.music, "theme.mp3", 30000)
	silent.SizeBytes = 5
	f.addMedia(t, silent)
	return f
}

// reel is a project using the clip twice and the music once.
func (f *exportFixture) reel(t *testing.T) *models.Project {
	t.Helper()
	doc := `{"tracks": [
		{"id": "v", "kind": "video", "name": "Video", "items": [
			{"id": "c1", "type": "clip", "resource_id": "` + f.clip.String() + `", "media": "video", "start": 0, "end": 3000},
			{"id": "c2", "type": "clip", "resource_id": "` + f.clip.String() + `", "media": "video", "start": 3000, "end": 6000, "offset": 3000}
		]},
		{"id": "a", "kind": "audio", "name": "Music", "items": [
			{"id": "m1", "type": "clip", "resource_id": "` + f.music.String() + `", "media": "audio", "start": 0, "end": 6000}
		]}
	]}`
	p, err := f.projects.Create(context.Background(), f.ana, f.brand, ProjectInput{Name: "Reel", Width: 1080, Height: 1920, Document: json.RawMessage(doc)})
	if err != nil {
		t.Fatal(err)
	}
	f.drain(t)
	return p
}

func (f *exportFixture) sizeOf(id uuid.UUID) int64 {
	if id == f.clip {
		return 2 << 20
	}
	return 5
}

// handOver puts every file the export needs.
func (f *exportFixture) handOver(t *testing.T, export *models.Export, sources []models.ExportSource) *models.Export {
	t.Helper()
	var err error
	for _, s := range sources {
		export, _, err = f.exports.PutSource(context.Background(), f.ana, export.ID, s.ResourceID, strings.NewReader(strings.Repeat("x", int(s.SizeBytes))))
		if err != nil {
			t.Fatal(err)
		}
	}
	return export
}

func exportEventData(t *testing.T, e models.OutboxEvent) events.ExportData {
	t.Helper()
	if e.Topic != events.TopicExports {
		t.Fatalf("topic = %q", e.Topic)
	}
	var env struct {
		Data events.ExportData `json:"data"`
	}
	if err := json.Unmarshal(e.Payload, &env); err != nil {
		t.Fatal(err)
	}
	if e.Key != env.Data.ID.String() {
		t.Fatalf("key %q, export %s", e.Key, env.Data.ID)
	}
	return env.Data
}

func TestCreateExport(t *testing.T) {
	ctx := context.Background()
	viewer, outsider := caller(), caller()
	f := newExportFixture(t, map[Caller]string{viewer: models.RoleViewer})
	p := f.reel(t)

	_, _, err := f.exports.Create(ctx, f.ana, p.ID, p.Version+1)
	wantErr(t, err, ErrVersionConflict)
	_, _, err = f.exports.Create(ctx, viewer, p.ID, p.Version)
	wantErr(t, err, ErrForbidden)
	_, _, err = f.exports.Create(ctx, outsider, p.ID, p.Version)
	wantErr(t, err, ErrProjectNotFound)
	_, _, err = f.exports.Create(ctx, f.ana, uuid.New(), 1)
	wantErr(t, err, ErrProjectNotFound)
	empty := f.project(t, f.ana, f.brand, "Empty")
	_, _, err = f.exports.Create(ctx, f.ana, empty.ID, empty.Version)
	var invalid *DocumentError
	if !errors.As(err, &invalid) || invalid.Fields["document"] != "has nothing to export" {
		t.Fatalf("empty project: %v", err)
	}
	f.drain(t)

	export, sources, err := f.exports.Create(ctx, f.ana, p.ID, p.Version)
	if err != nil {
		t.Fatal(err)
	}
	if export.Status != models.ExportWaiting || export.Duration != 6000 || export.Width != 1080 || export.FPS != 30 ||
		export.Name != "Reel" || export.ProjectVersion != p.Version || export.CreatedBy != f.ana.ID {
		t.Fatalf("export = %+v", export)
	}
	// The clip is used twice but handed over once.
	if len(sources) != 2 {
		t.Fatalf("sources = %+v", sources)
	}
	for _, s := range sources {
		if s.SizeBytes != f.sizeOf(s.ResourceID) || !s.HasAudio || s.ReceivedAt != nil {
			t.Fatalf("source = %+v", s)
		}
	}
	evs := f.wantEvents(t, events.TypeExportCreated)
	if d := exportEventData(t, evs[0]); d.ID != export.ID || d.ProjectID != p.ID || d.BrandID != f.brand || d.Status != models.ExportWaiting {
		t.Fatalf("export.created = %+v", d)
	}

	_, _, err = f.exports.Create(ctx, f.ana, p.ID, p.Version)
	wantErr(t, err, ErrExportUnfinished)

	// A viewer sees the export; an outsider does not.
	if _, got, err := f.exports.Get(ctx, viewer, export.ID); err != nil || len(got) != 2 {
		t.Fatalf("viewer get: %v %v", got, err)
	}
	_, _, err = f.exports.Get(ctx, outsider, export.ID)
	wantErr(t, err, ErrExportNotFound)
	list, total, err := f.exports.List(ctx, viewer, p.ID, repositories.ExportFilter{Sort: "-created_at", Page: repositories.Page{Page: 1, PerPage: 20}})
	if err != nil || total != 1 || list[0].ID != export.ID || list[0].Document != nil {
		t.Fatalf("list = %+v, %d, %v", list, total, err)
	}

	// A file deleted since the last save stops the next export.
	if err := f.exports.Delete(ctx, f.ana, export.ID); err != nil {
		t.Fatal(err)
	}
	f.wantEvents(t, events.TypeExportDeleted)
	if err := f.media.HandleBrandEvent(ctx, brandEvent(t, events.TypeResourceRemoved, events.ResourceRemovedData{BrandID: f.brand, ResourceID: f.music})); err != nil {
		t.Fatal(err)
	}
	_, _, err = f.exports.Create(ctx, f.ana, p.ID, p.Version)
	if !errors.As(err, &invalid) || invalid.Fields["document.tracks[1].items[0].resource_id"] == "" {
		t.Fatalf("deleted file: %v", err)
	}
}

func TestPutSource(t *testing.T) {
	ctx := context.Background()
	viewer := caller()
	f := newExportFixture(t, map[Caller]string{viewer: models.RoleViewer})
	p := f.reel(t)
	export, _, err := f.exports.Create(ctx, f.ana, p.ID, p.Version)
	if err != nil {
		t.Fatal(err)
	}

	_, _, err = f.exports.PutSource(ctx, f.ana, export.ID, f.music, strings.NewReader("1234"))
	wantErr(t, err, ErrSourceSize)
	_, _, err = f.exports.PutSource(ctx, f.ana, export.ID, uuid.New(), strings.NewReader("12345"))
	wantErr(t, err, ErrSourceNotFound)
	_, _, err = f.exports.PutSource(ctx, viewer, export.ID, f.music, strings.NewReader("12345"))
	wantErr(t, err, ErrForbidden)
	_, _, err = f.exports.PutSource(ctx, f.ana, uuid.New(), f.music, strings.NewReader("12345"))
	wantErr(t, err, ErrExportNotFound)
	if _, err := os.Stat(filepath.Join(f.files.Dir(export.ID), storage.SourceName(f.music))); !os.IsNotExist(err) {
		t.Fatalf("a refused file was kept: %v", err)
	}

	got, sources, err := f.exports.PutSource(ctx, f.ana, export.ID, f.music, strings.NewReader("12345"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != models.ExportWaiting {
		t.Fatalf("status after one of two = %s", got.Status)
	}
	received := 0
	for _, s := range sources {
		if s.ReceivedAt != nil {
			received++
		}
	}
	if received != 1 {
		t.Fatalf("received = %d", received)
	}
	select {
	case <-f.queue.Ready():
		t.Fatal("the queue was woken before the export was ready")
	default:
	}

	got, _, err = f.exports.PutSource(ctx, f.ana, export.ID, f.clip, strings.NewReader(strings.Repeat("x", 2<<20)))
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != models.ExportQueued {
		t.Fatalf("status after all = %s", got.Status)
	}
	select {
	case <-f.queue.Ready():
	default:
		t.Fatal("the queue was not woken")
	}
	_, _, err = f.exports.PutSource(ctx, f.ana, export.ID, f.music, strings.NewReader("12345"))
	wantErr(t, err, ErrExportNotWaiting)
}

func TestRenderExport(t *testing.T) {
	ctx := context.Background()
	viewer := caller()
	f := newExportFixture(t, map[Caller]string{viewer: models.RoleViewer})
	p := f.reel(t)
	export, sources, err := f.exports.Create(ctx, f.ana, p.ID, p.Version)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = f.exports.File(ctx, viewer, export.ID)
	wantErr(t, err, ErrExportNotDone)
	if f.worker.RenderNext(ctx) {
		t.Fatal("a waiting export was rendered")
	}
	f.handOver(t, export, sources)
	f.drain(t)

	var seen float64
	f.renderer.run = func(ctx context.Context, job render.Job, progress func(int64)) error {
		progress(3000)
		e, _ := f.store.Exports.Find(ctx, export.ID)
		seen = e.Progress
		return os.WriteFile(filepath.Join(job.Dir, job.Output), []byte("mp4 bytes"), 0o600)
	}
	if !f.worker.RenderNext(ctx) {
		t.Fatal("nothing rendered")
	}
	if f.worker.RenderNext(ctx) {
		t.Fatal("rendered twice")
	}
	if seen < 0.49 || seen > 0.51 {
		t.Fatalf("progress during the render = %v", seen)
	}
	job := f.renderer.jobs[0]
	if job.Width != 1080 || job.Height != 1920 || job.Duration != 6000 || job.Dir != f.files.Dir(export.ID) || job.Output != storage.OutputName ||
		len(job.Sources) != 2 || job.Sources[f.music.String()].Path != storage.SourceName(f.music) || !job.Sources[f.clip.String()].HasAudio {
		t.Fatalf("job = %+v", job)
	}
	if _, err := os.Stat(filepath.Join(f.files.Dir(export.ID), "sources")); !os.IsNotExist(err) {
		t.Fatalf("sources kept after the render: %v", err)
	}

	done, _, err := f.exports.Get(ctx, viewer, export.ID)
	if err != nil {
		t.Fatal(err)
	}
	if done.Status != models.ExportDone || done.Progress != 1 || done.SizeBytes == nil || *done.SizeBytes != 9 ||
		done.StartedAt == nil || done.FinishedAt == nil || done.Error != nil {
		t.Fatalf("done = %+v", done)
	}
	evs := f.wantEvents(t, events.TypeExportFinished)
	if d := exportEventData(t, evs[0]); d.Status != models.ExportDone || d.SizeBytes == nil || d.FinishedAt == nil {
		t.Fatalf("export.finished = %+v", d)
	}
	_, path, err := f.exports.File(ctx, viewer, export.ID)
	if err != nil || path != f.files.OutputPath(export.ID) {
		t.Fatalf("file = %q, %v", path, err)
	}

	// Saved to the brand's files once.
	saved := uuid.New()
	_, err = f.exports.SetResource(ctx, viewer, export.ID, saved)
	wantErr(t, err, ErrForbidden)
	got, err := f.exports.SetResource(ctx, f.ana, export.ID, saved)
	if err != nil || got.ResourceID == nil || *got.ResourceID != saved {
		t.Fatalf("saved = %+v, %v", got, err)
	}
	if d := exportEventData(t, f.wantEvents(t, events.TypeExportSaved)[0]); d.ResourceID == nil || *d.ResourceID != saved {
		t.Fatalf("export.saved = %+v", d)
	}
	_, err = f.exports.SetResource(ctx, f.ana, export.ID, uuid.New())
	wantErr(t, err, ErrAlreadySaved)
	// Deleting that file in the brand lets the export be saved again.
	if err := f.media.HandleBrandEvent(ctx, brandEvent(t, events.TypeResourceRemoved, events.ResourceRemovedData{BrandID: f.brand, ResourceID: saved})); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := f.exports.Get(ctx, f.ana, export.ID); got.ResourceID != nil {
		t.Fatalf("resource kept after its file was deleted: %v", got.ResourceID)
	}

	// A new export can start once the last one finished.
	if _, _, err := f.exports.Create(ctx, f.ana, p.ID, p.Version); err != nil {
		t.Fatal(err)
	}
	if err := f.exports.Delete(ctx, f.ana, export.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f.files.Dir(export.ID)); !os.IsNotExist(err) {
		t.Fatalf("files kept after delete: %v", err)
	}
}

func TestRenderFailures(t *testing.T) {
	ctx := context.Background()
	f := newExportFixture(t, nil)

	start := func(t *testing.T) *models.Export {
		t.Helper()
		p := f.reel(t)
		export, sources, err := f.exports.Create(ctx, f.ana, p.ID, p.Version)
		if err != nil {
			t.Fatal(err)
		}
		f.handOver(t, export, sources)
		f.drain(t)
		return export
	}

	t.Run("FFmpeg fails", func(t *testing.T) {
		export := start(t)
		f.renderer.run = func(ctx context.Context, job render.Job, progress func(int64)) error {
			_ = os.WriteFile(filepath.Join(job.Dir, job.Output), []byte("half"), 0o600)
			return errors.New("ffmpeg: exit status 1: Invalid data found")
		}
		f.worker.RenderNext(ctx)
		got, _, _ := f.exports.Get(ctx, f.ana, export.ID)
		if got.Status != models.ExportFailed || got.Error == nil || *got.Error != reasonRenderFailed || got.SizeBytes != nil {
			t.Fatalf("failed export = %+v", got)
		}
		if _, err := os.Stat(f.files.OutputPath(export.ID)); !os.IsNotExist(err) {
			t.Fatal("a broken output was kept")
		}
		if d := exportEventData(t, f.wantEvents(t, events.TypeExportFinished)[0]); d.Status != models.ExportFailed {
			t.Fatalf("export.finished = %+v", d)
		}
		_, _, err := f.exports.File(ctx, f.ana, export.ID)
		wantErr(t, err, ErrExportNotDone)
	})

	t.Run("deleted while rendering", func(t *testing.T) {
		export := start(t)
		f.renderer.run = func(ctx context.Context, job render.Job, progress func(int64)) error {
			if err := f.exports.Delete(context.Background(), f.ana, export.ID); err != nil {
				t.Error(err)
			}
			progress(1000)
			return ctx.Err()
		}
		f.worker.RenderNext(ctx)
		f.wantEvents(t, events.TypeExportDeleted)
		if _, err := os.Stat(f.files.Dir(export.ID)); !os.IsNotExist(err) {
			t.Fatal("files kept after a delete during the render")
		}
	})

	t.Run("interrupted by a restart", func(t *testing.T) {
		export := start(t)
		stopped, stop := context.WithCancel(ctx)
		f.renderer.run = func(ctx context.Context, job render.Job, progress func(int64)) error {
			stop()
			return ctx.Err()
		}
		f.worker.RenderNext(stopped)
		got, _, _ := f.exports.Get(ctx, f.ana, export.ID)
		if got.Status != models.ExportRendering {
			t.Fatalf("status after shutdown = %s", got.Status)
		}
		f.wantEvents(t)
		if err := f.worker.Recover(ctx); err != nil {
			t.Fatal(err)
		}
		if got, _, _ := f.exports.Get(ctx, f.ana, export.ID); got.Status != models.ExportQueued || got.StartedAt != nil {
			t.Fatalf("after recover = %+v", got)
		}
		f.renderer.run = nil
		f.worker.RenderNext(ctx)
		if got, _, _ := f.exports.Get(ctx, f.ana, export.ID); got.Status != models.ExportDone {
			t.Fatalf("after the second try = %s", got.Status)
		}
	})
}

func TestExportCleanup(t *testing.T) {
	ctx := context.Background()
	f := newExportFixture(t, nil)
	p := f.reel(t)
	export, _, err := f.exports.Create(ctx, f.ana, p.ID, p.Version)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.exports.PutSource(ctx, f.ana, export.ID, f.music, strings.NewReader("12345")); err != nil {
		t.Fatal(err)
	}
	f.drain(t)

	// Not yet too old: kept waiting.
	if err := f.worker.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := f.exports.Get(ctx, f.ana, export.ID); got.Status != models.ExportWaiting {
		t.Fatalf("status = %s", got.Status)
	}
	f.wantEvents(t)

	// Waiting longer than the limit fails it.
	f.worker.waitingLimit = 0
	old := time.Now().Add(-time.Hour)
	// A directory of an export that is gone, and one of an export that exists.
	gone := uuid.New()
	for _, id := range []uuid.UUID{gone, export.ID} {
		if err := os.MkdirAll(f.files.Dir(id), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(f.files.Dir(id), old, old); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.worker.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	got, _, _ := f.exports.Get(ctx, f.ana, export.ID)
	if got.Status != models.ExportFailed || got.Error == nil || *got.Error != reasonNotHandedOver {
		t.Fatalf("expired export = %+v", got)
	}
	f.wantEvents(t, events.TypeExportFinished)
	if _, err := os.Stat(f.files.Dir(gone)); !os.IsNotExist(err) {
		t.Fatal("the files of a gone export were kept")
	}
	if _, err := os.Stat(f.files.Dir(export.ID)); err != nil {
		t.Fatalf("the files of an existing export were removed: %v", err)
	}

	// Deleting the project takes its exports along; the cleanup then
	// removes their files.
	if err := f.projects.Delete(ctx, f.ana, p.ID); err != nil {
		t.Fatal(err)
	}
	_, _, err = f.exports.Get(ctx, f.ana, export.ID)
	wantErr(t, err, ErrExportNotFound)
	if err := f.worker.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f.files.Dir(export.ID)); !os.IsNotExist(err) {
		t.Fatal("the files of a deleted project's export were kept")
	}
}

// A project of texts alone needs no files: its export is queued at once and
// renders with the real FFmpeg, when it is installed.
func TestExportTextsOnly(t *testing.T) {
	ctx := context.Background()
	f := newExportFixture(t, nil)
	renderer, err := render.New("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	fontDir, err := filepath.Abs("../../fonts")
	if err != nil {
		t.Fatal(err)
	}
	f.worker = NewExportWorker(f.store, f.files, renderer, render.Fonts{
		Regular: filepath.Join(fontDir, "Geist-Regular.ttf"), SemiBold: filepath.Join(fontDir, "Geist-SemiBold.ttf"),
	}, f.queue, time.Minute)
	doc := `{"tracks": [{"id": "t", "kind": "text", "name": "Titles", "items": [
		{"id": "t1", "type": "text", "start": 0, "end": 1000, "text": "Autumn roast", "x": 0.5, "y": 0.5, "size": 24, "color": "#ffffff"}
	]}]}`
	p, err := f.projects.Create(ctx, f.ana, f.brand, ProjectInput{Name: "Title card", Width: 320, Height: 180, Document: json.RawMessage(doc)})
	if err != nil {
		t.Fatal(err)
	}
	export, sources, err := f.exports.Create(ctx, f.ana, p.ID, p.Version)
	if err != nil {
		t.Fatal(err)
	}
	if export.Status != models.ExportQueued || len(sources) != 0 {
		t.Fatalf("export = %s with %d sources", export.Status, len(sources))
	}
	if !f.worker.RenderNext(ctx) {
		t.Fatal("nothing rendered")
	}
	got, _, _ := f.exports.Get(ctx, f.ana, export.ID)
	if got.Status != models.ExportDone || got.SizeBytes == nil || *got.SizeBytes < 1000 {
		t.Fatalf("export = %+v", got)
	}
}
