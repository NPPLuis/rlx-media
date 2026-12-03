package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/media"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/providers"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/storage"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

// fakeGenerator stands in for a provider.
type fakeGenerator struct {
	mu          sync.Mutex
	contentType string
	body        string
	err         error
	// started, when set, is closed when Generate begins; Generate then
	// reports progress and waits for release or the end of its context.
	started chan struct{}
	release chan struct{}
	got     []providers.Request
	// sources are the contents of the sound files handed to Generate.
	sources []string
}

// fakeSound stands in for FFmpeg: it copies the file with a prefix, or
// fails with err.
type fakeSound struct {
	err error
	in  []string
}

func (s *fakeSound) ExtractSound(_ context.Context, in, out string) error {
	s.in = append(s.in, in)
	if s.err != nil {
		return s.err
	}
	b, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	return os.WriteFile(out, append([]byte("SOUND:"), b...), 0o600)
}

func (g *fakeGenerator) Voices() []string { return []string{"alloy", "coral"} }

func (g *fakeGenerator) Generate(ctx context.Context, req providers.Request, progress func(float64)) (*providers.Result, error) {
	g.mu.Lock()
	g.got = append(g.got, req)
	if req.Source != "" {
		b, _ := os.ReadFile(req.Source)
		g.sources = append(g.sources, string(b))
	}
	g.mu.Unlock()
	if g.started != nil {
		close(g.started)
		progress(0.25)
		select {
		case <-g.release:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if g.err != nil {
		return nil, g.err
	}
	return &providers.Result{ContentType: g.contentType, Body: io.NopCloser(strings.NewReader(g.body))}, nil
}

type fixture struct {
	db        *gorm.DB
	store     *repositories.Store
	files     *storage.Results
	sources   *storage.Results
	image     *fakeGenerator
	voice     *fakeGenerator
	subtitles *fakeGenerator
	cutout    *fakeGenerator
	sound     *fakeSound
	jobs      *JobService
	worker    *Worker
	sync      *BrandSync
}

// newFixture configures images, voice, subtitles and cutouts, not video.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	db := databasetest.Open(t)
	store := repositories.NewStore(db)
	files, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sources, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{
		db:        db,
		store:     store,
		files:     files,
		sources:   sources,
		image:     &fakeGenerator{contentType: "image/png", body: "PNGDATA"},
		voice:     &fakeGenerator{contentType: "audio/mpeg", body: "MP3DATA"},
		subtitles: &fakeGenerator{contentType: "text/vtt", body: "WEBVTT\n\n00:00.000 --> 00:01.000\nHello.\n"},
		cutout:    &fakeGenerator{contentType: "image/png", body: "CUTOUT PNG"},
		sound:     &fakeSound{},
		sync:      NewBrandSync(store),
	}
	set := providers.NewSet(map[string]providers.Provider{
		models.KindImage:     {Name: "fake", Generator: f.image},
		models.KindVoice:     {Name: "fake", Generator: f.voice},
		models.KindSubtitles: {Name: "fake", Generator: f.subtitles},
		models.KindCutout:    {Name: "fake", Generator: f.cutout},
	})
	queue := NewQueue()
	f.jobs = NewJobService(store, files, sources, set, queue)
	f.worker = NewWorker(store, files, sources, set, queue, f.sound, time.Minute)
	return f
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
		"brand_id": id, "owner_id": owner.ID, "name": "Northwind Coffee", "short_description": "Small-batch roaster.",
		"colors": []map[string]string{{"name": "Espresso", "hex": "#3B2A20"}}, "updated_at": time.Now().UTC(),
	}))
	for c, role := range members {
		f.apply(t, brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: id, UserID: c.ID, Role: role}))
	}
	return id
}

func (f *fixture) outbox(t *testing.T, eventType string) int64 {
	t.Helper()
	var n int64
	if err := f.db.Model(&models.OutboxEvent{}).Where("type = ?", eventType).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

func (f *fixture) job(t *testing.T, id uuid.UUID) *models.Job {
	t.Helper()
	job, err := f.store.Jobs.Find(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func person() Caller { return Caller{ID: uuid.Must(uuid.NewV7())} }

func TestBrandSync(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, editor := person(), person()
	brandID := f.brand(t, owner, map[Caller]string{editor: models.RoleEditor})

	brand, err := f.store.Brands.Find(ctx, brandID)
	if err != nil || brand.Name != "Northwind Coffee" || len(brand.Colors) != 1 || brand.Colors[0].Hex != "#3B2A20" {
		t.Fatalf("brand = %+v, %v", brand, err)
	}

	f.apply(t, brandEvent(t, events.TypeBrandUpdated, map[string]any{
		"brand_id": brandID, "owner_id": owner.ID, "name": "Northwind", "short_description": "", "colors": []any{}, "updated_at": time.Now().UTC(),
	}))
	brand, _ = f.store.Brands.Find(ctx, brandID)
	if brand.Name != "Northwind" || len(brand.Colors) != 0 {
		t.Fatalf("updated brand = %+v", brand)
	}

	// A redelivered event is ignored: the removal stays.
	added := brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: brandID, UserID: editor.ID, Role: models.RoleViewer})
	f.apply(t, added, brandEvent(t, events.TypeCollaboratorRemoved, events.CollaboratorData{BrandID: brandID, UserID: editor.ID}), added)
	if role, _ := f.store.Members.Role(ctx, brandID, editor.ID); role != "" {
		t.Fatalf("redelivered event re-added the member as %q", role)
	}

	bad := events.Incoming{ID: uuid.Must(uuid.NewV7()), Type: events.TypeCollaboratorAdded, Data: json.RawMessage(`{"brand_id":"` + brandID.String() + `","user_id":"` + editor.ID.String() + `","role":"boss"}`)}
	if err := f.sync.HandleBrandEvent(ctx, bad); !errors.Is(err, events.ErrMalformed) {
		t.Fatalf("unknown role: %v", err)
	}

	job, err := f.jobs.Create(ctx, owner, brandID, NewJob{Kind: models.KindImage, Prompt: "A cup"})
	if err != nil {
		t.Fatal(err)
	}
	f.apply(t, brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: brandID}))
	if _, err := f.store.Brands.Find(ctx, brandID); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("brand after deletion: %v", err)
	}
	if _, err := f.store.Jobs.Find(ctx, job.ID); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("job after brand deletion: %v", err)
	}
	if role, _ := f.store.Members.Role(ctx, brandID, owner.ID); role != "" {
		t.Fatal("owner kept after brand deletion")
	}
	if n := f.outbox(t, events.TypeJobDeleted); n != 1 {
		t.Fatalf("job.deleted events = %d, want 1", n)
	}
}

func TestCreateJobAccess(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, editor, viewer, outsider := person(), person(), person(), person()
	admin := Caller{ID: uuid.Must(uuid.NewV7()), Admin: true}
	brandID := f.brand(t, owner, map[Caller]string{editor: models.RoleEditor, viewer: models.RoleViewer})
	image := NewJob{Kind: models.KindImage, Prompt: "A cup of coffee", Options: models.JobOptions{Size: "portrait"}}

	tests := []struct {
		name    string
		caller  Caller
		brand   uuid.UUID
		req     NewJob
		wantErr error
	}{
		{"owner", owner, brandID, image, nil},
		{"editor", editor, brandID, image, nil},
		{"admin", admin, brandID, image, nil},
		{"viewer", viewer, brandID, image, ErrForbidden},
		{"outsider", outsider, brandID, image, ErrBrandNotFound},
		{"unknown brand for an admin", admin, uuid.Must(uuid.NewV7()), image, ErrBrandNotFound},
		{"video is not configured", owner, brandID, NewJob{Kind: models.KindVideo, Prompt: "Waves"}, ErrNotConfigured},
		{"an outsider learns nothing about configuration", outsider, brandID, NewJob{Kind: models.KindVideo, Prompt: "Waves"}, ErrBrandNotFound},
		{"invalid settings", owner, brandID, NewJob{Kind: models.KindVoice, Prompt: "Hi", Options: models.JobOptions{Voice: "nova"}}, ErrInvalid},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job, err := f.jobs.Create(ctx, tt.caller, tt.brand, tt.req)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if job.Status != models.JobQueued || job.Provider != "fake" || job.CreatedBy != tt.caller.ID || job.Options.Size != "portrait" {
				t.Fatalf("job = %+v", job)
			}
			want := "A cup of coffee\n\nThis is for the brand “Northwind Coffee”. About the brand: Small-batch roaster.\nBrand colors: Espresso #3B2A20."
			if !strings.HasPrefix(job.FullPrompt, want) {
				t.Fatalf("full prompt = %q", job.FullPrompt)
			}
		})
	}
	if n := f.outbox(t, events.TypeJobCreated); n != 3 {
		t.Fatalf("job.created events = %d, want 3", n)
	}

	// Listing: any member, newest first, with filters.
	if _, err := f.jobs.Create(ctx, owner, brandID, NewJob{Kind: models.KindVoice, Prompt: "Hello."}); err != nil {
		t.Fatal(err)
	}
	list, total, err := f.jobs.List(ctx, viewer, brandID, repositories.JobFilter{Sort: "-created_at", Page: repositories.Page{Page: 1, PerPage: 2}})
	if err != nil || total != 4 || len(list) != 2 || list[0].Kind != models.KindVoice {
		t.Fatalf("list = %d of %d, %v", len(list), total, err)
	}
	list, total, _ = f.jobs.List(ctx, viewer, brandID, repositories.JobFilter{Kind: models.KindImage, Status: models.JobQueued, Sort: "created_at", Page: repositories.Page{Page: 1, PerPage: 20}})
	if total != 3 || list[0].CreatedBy != owner.ID {
		t.Fatalf("filtered list = %d, first by %v", total, list[0].CreatedBy)
	}
	if _, _, err := f.jobs.List(ctx, outsider, brandID, repositories.JobFilter{Page: repositories.Page{Page: 1, PerPage: 20}}); !errors.Is(err, ErrBrandNotFound) {
		t.Fatalf("outsider list: %v", err)
	}
}

func TestWorkerRunsAndSaves(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, viewer := person(), person()
	brandID := f.brand(t, owner, map[Caller]string{viewer: models.RoleViewer})
	job, err := f.jobs.Create(ctx, owner, brandID, NewJob{Kind: models.KindVoice, Prompt: "Fresh beans every Monday."})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.jobs.File(ctx, viewer, job.ID); !errors.Is(err, ErrJobNotDone) {
		t.Fatalf("file before the run: %v", err)
	}
	if !f.worker.RunNext(ctx) {
		t.Fatal("no job was run")
	}
	if f.worker.RunNext(ctx) {
		t.Fatal("a second job was run")
	}
	if got := f.voice.got[0]; got.Prompt != "Fresh beans every Monday." || got.Options.Voice != "alloy" {
		t.Fatalf("sent %+v", got)
	}
	done := f.job(t, job.ID)
	if done.Status != models.JobDone || done.Progress != 1 || *done.ContentType != "audio/mpeg" || *done.SizeBytes != 7 || done.FinishedAt == nil || done.Error != nil {
		t.Fatalf("job = %+v", done)
	}
	_, path, err := f.jobs.File(ctx, viewer, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != "MP3DATA" {
		t.Fatalf("result = %q", b)
	}
	if n := f.outbox(t, events.TypeJobFinished); n != 1 {
		t.Fatalf("job.finished events = %d", n)
	}

	resource := uuid.Must(uuid.NewV7())
	if _, err := f.jobs.SetResource(ctx, viewer, job.ID, resource); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer save: %v", err)
	}
	saved, err := f.jobs.SetResource(ctx, owner, job.ID, resource)
	if err != nil || *saved.ResourceID != resource {
		t.Fatalf("save = %+v, %v", saved, err)
	}
	if _, err := f.jobs.SetResource(ctx, owner, job.ID, uuid.Must(uuid.NewV7())); !errors.Is(err, ErrAlreadySaved) {
		t.Fatalf("second save: %v", err)
	}
	f.apply(t, brandEvent(t, events.TypeResourceRemoved, events.ResourceRemovedData{BrandID: brandID, ResourceID: resource}))
	if f.job(t, job.ID).ResourceID != nil {
		t.Fatal("a deleted brand file is still recorded")
	}

	if err := f.jobs.Delete(ctx, viewer, job.ID); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer delete: %v", err)
	}
	if err := f.jobs.Delete(ctx, owner, job.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the result outlived its job")
	}
	if _, err := f.jobs.Get(ctx, owner, job.ID); !errors.Is(err, ErrJobNotFound) {
		t.Fatalf("get after delete: %v", err)
	}
}

func TestWorkerFailures(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		timeout    time.Duration
		block      bool
		wantReason string
	}{
		{"provider reason", &providers.Error{Reason: "The provider refused this prompt under its content rules."}, time.Minute, false, "The provider refused this prompt under its content rules."},
		{"other error", errors.New("dial tcp: refused"), time.Minute, false, reasonFailed},
		{"timeout", nil, 50 * time.Millisecond, true, reasonTimedOut},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			ctx := context.Background()
			owner := person()
			brandID := f.brand(t, owner, nil)
			f.image.err = tt.err
			if tt.block {
				f.image.started, f.image.release = make(chan struct{}), make(chan struct{})
			}
			f.worker.timeout = tt.timeout
			job, err := f.jobs.Create(ctx, owner, brandID, NewJob{Kind: models.KindImage, Prompt: "A cup"})
			if err != nil {
				t.Fatal(err)
			}
			f.worker.RunNext(ctx)
			failed := f.job(t, job.ID)
			if failed.Status != models.JobFailed || failed.Error == nil || *failed.Error != tt.wantReason || failed.SizeBytes != nil {
				t.Fatalf("job = %+v (error %v)", failed, failed.Error)
			}
			if _, err := os.Stat(f.files.Path(job.ID)); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("a failed job left a file")
			}
		})
	}
}

func TestDeleteWhileRunning(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := person()
	brandID := f.brand(t, owner, nil)
	f.image.started, f.image.release = make(chan struct{}), make(chan struct{})
	job, err := f.jobs.Create(ctx, owner, brandID, NewJob{Kind: models.KindImage, Prompt: "A cup"})
	if err != nil {
		t.Fatal(err)
	}
	ran := make(chan struct{})
	go func() {
		f.worker.RunNext(ctx)
		close(ran)
	}()
	<-f.image.started
	if err := f.jobs.Delete(ctx, owner, job.ID); err != nil {
		t.Fatal(err)
	}
	close(f.image.release)
	<-ran
	if _, err := os.Stat(f.files.Path(job.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the result of a deleted job was kept")
	}
	if n := f.outbox(t, events.TypeJobFinished); n != 0 {
		t.Fatalf("job.finished events = %d for a deleted job", n)
	}
}

func TestRecoverAndCleanup(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := person()
	brandID := f.brand(t, owner, nil)
	job, err := f.jobs.Create(ctx, owner, brandID, NewJob{Kind: models.KindImage, Prompt: "A cup"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.Jobs.Claim(ctx, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := f.worker.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	failed := f.job(t, job.ID)
	if failed.Status != models.JobFailed || *failed.Error != reasonRestarted {
		t.Fatalf("job after a restart = %+v", failed)
	}

	kept, gone := job.ID, uuid.Must(uuid.NewV7())
	for _, id := range []uuid.UUID{kept, gone} {
		if _, err := f.files.Write(id, strings.NewReader("x"), 10); err != nil {
			t.Fatal(err)
		}
		past := time.Now().Add(-time.Hour)
		os.Chtimes(f.files.Path(id), past, past)
	}
	if err := f.worker.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f.files.Path(kept)); err != nil {
		t.Fatal("the cleanup removed the file of a job that exists")
	}
	if _, err := os.Stat(f.files.Path(gone)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the cleanup kept the file of a gone job")
	}
}

// subtitleJob starts a subtitle job for a file of the given content.
func (f *fixture) subtitleJob(t *testing.T, caller Caller, brandID uuid.UUID, content string) *models.Job {
	t.Helper()
	job, err := f.jobs.Create(context.Background(), caller, brandID, NewJob{
		Kind:    models.KindSubtitles,
		Prompt:  "Ingrid Dahl",
		Options: models.JobOptions{Format: "vtt", Language: "nb"},
		Source:  &Source{ResourceID: uuid.Must(uuid.NewV7()), Name: "Interview.mp4", SizeBytes: int64(len(content))},
	})
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func TestSubtitles(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, editor, viewer, outsider := person(), person(), person(), person()
	brandID := f.brand(t, owner, map[Caller]string{editor: models.RoleEditor, viewer: models.RoleViewer})
	const content = "MP4 FILE CONTENT"

	job := f.subtitleJob(t, editor, brandID, content)
	if job.Status != models.JobWaiting || *job.SourceName != "Interview.mp4" || *job.SourceSizeBytes != int64(len(content)) || job.FullPrompt != "Northwind Coffee. Ingrid Dahl" {
		t.Fatalf("job = %+v", job)
	}
	if f.worker.RunNext(ctx) {
		t.Fatal("a job waiting for its file was run")
	}

	for _, tt := range []struct {
		name    string
		caller  Caller
		body    string
		wantErr error
	}{
		{"viewer", viewer, content, ErrForbidden},
		{"outsider", outsider, content, ErrJobNotFound},
		{"too short", editor, content[:4], ErrInvalid},
		{"too long", editor, content + "!", ErrInvalid},
		{"empty", editor, "", ErrInvalid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.jobs.PutSource(ctx, tt.caller, job.ID, strings.NewReader(tt.body)); !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if _, err := os.Stat(f.sources.Path(job.ID)); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("a refused file was kept")
			}
		})
	}

	queued, err := f.jobs.PutSource(ctx, owner, job.ID, strings.NewReader(content))
	if err != nil || queued.Status != models.JobQueued {
		t.Fatalf("put = %+v, %v", queued, err)
	}
	if _, err := f.jobs.PutSource(ctx, owner, job.ID, strings.NewReader(content)); !errors.Is(err, ErrJobNotWaiting) {
		t.Fatalf("second put: %v", err)
	}

	if !f.worker.RunNext(ctx) {
		t.Fatal("no job was run")
	}
	got := f.subtitles.got[0]
	if got.Prompt != "Northwind Coffee. Ingrid Dahl" || got.Options.Format != "vtt" || got.Options.Language != "nb" || f.subtitles.sources[0] != "SOUND:"+content {
		t.Fatalf("sent %+v with sound %q", got, f.subtitles.sources)
	}
	if _, err := os.Stat(got.Source); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the extracted sound outlived the generation")
	}
	if _, err := os.Stat(f.sources.Path(job.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the handed-over file outlived the job's run")
	}
	done := f.job(t, job.ID)
	if done.Status != models.JobDone || *done.ContentType != "text/vtt" {
		t.Fatalf("job = %+v", done)
	}
	_, path, err := f.jobs.File(ctx, viewer, job.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); !strings.HasPrefix(string(b), "WEBVTT") {
		t.Fatalf("result = %q", b)
	}
	if n := f.outbox(t, events.TypeJobFinished); n != 1 {
		t.Fatalf("job.finished events = %d", n)
	}

	// A waiting job deleted with its file.
	other := f.subtitleJob(t, owner, brandID, content)
	if _, err := f.sources.Write(other.ID, strings.NewReader("partial"), 100); err != nil {
		t.Fatal(err)
	}
	if err := f.jobs.Delete(ctx, editor, other.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f.sources.Path(other.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the file of a deleted job was kept")
	}
	if _, err := f.jobs.PutSource(ctx, owner, other.ID, strings.NewReader(content)); !errors.Is(err, ErrJobNotFound) {
		t.Fatalf("put to a deleted job: %v", err)
	}
}

func TestSubtitleFailures(t *testing.T) {
	tests := []struct {
		name       string
		soundErr   error
		wantReason string
	}{
		{"no sound", fmt.Errorf("%w: Stream map '0:a:0' matches no streams", media.ErrNoSound), reasonNoSound},
		{"not a recording", fmt.Errorf("%w: Invalid data found", media.ErrUnreadable), reasonUnreadable},
		{"ffmpeg missing", errors.New("exec: not found"), reasonFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(t)
			ctx := context.Background()
			owner := person()
			brandID := f.brand(t, owner, nil)
			f.sound.err = tt.soundErr
			job := f.subtitleJob(t, owner, brandID, "notes")
			if _, err := f.jobs.PutSource(ctx, owner, job.ID, strings.NewReader("notes")); err != nil {
				t.Fatal(err)
			}
			f.worker.RunNext(ctx)
			failed := f.job(t, job.ID)
			if failed.Status != models.JobFailed || *failed.Error != tt.wantReason {
				t.Fatalf("job = %+v (error %v)", failed, failed.Error)
			}
			if len(f.subtitles.got) != 0 {
				t.Fatal("the provider was called for a file without sound")
			}
			if _, err := os.Stat(f.sources.Path(job.ID)); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("a failed job kept its file")
			}
		})
	}
}

func TestSubtitleCleanup(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := person()
	brandID := f.brand(t, owner, nil)
	stale := f.subtitleJob(t, owner, brandID, "abc")
	fresh := f.subtitleJob(t, owner, brandID, "abc")
	if err := f.db.Model(&models.Job{}).Where("id = ?", stale.ID).Update("created_at", time.Now().UTC().Add(-SourceWait-time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	gone := uuid.Must(uuid.NewV7())
	for _, id := range []uuid.UUID{stale.ID, fresh.ID, gone} {
		if _, err := f.sources.Write(id, strings.NewReader("abc"), 10); err != nil {
			t.Fatal(err)
		}
		past := time.Now().Add(-time.Hour)
		os.Chtimes(f.sources.Path(id), past, past)
	}
	if err := f.worker.Cleanup(ctx); err != nil {
		t.Fatal(err)
	}
	if j := f.job(t, stale.ID); j.Status != models.JobFailed || *j.Error != reasonNoSource {
		t.Fatalf("stale job = %+v", j)
	}
	if j := f.job(t, fresh.ID); j.Status != models.JobWaiting {
		t.Fatalf("fresh job = %+v", j)
	}
	if n := f.outbox(t, events.TypeJobFinished); n != 1 {
		t.Fatalf("job.finished events = %d, want 1", n)
	}
	for id, wantKept := range map[uuid.UUID]bool{stale.ID: false, fresh.ID: true, gone: false} {
		_, err := os.Stat(f.sources.Path(id))
		if kept := err == nil; kept != wantKept {
			t.Fatalf("file of %v kept = %v, want %v", id, kept, wantKept)
		}
	}
}

func TestCutout(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner, viewer := person(), person()
	brandID := f.brand(t, owner, map[Caller]string{viewer: models.RoleViewer})
	const content = "JPEG IMAGE"
	newCutout := NewJob{Kind: models.KindCutout, Source: &Source{ResourceID: uuid.Must(uuid.NewV7()), Name: "Mug.jpg", SizeBytes: int64(len(content))}}

	if _, err := f.jobs.Create(ctx, viewer, brandID, newCutout); !errors.Is(err, ErrForbidden) {
		t.Fatalf("viewer create: %v", err)
	}
	job, err := f.jobs.Create(ctx, owner, brandID, newCutout)
	if err != nil {
		t.Fatal(err)
	}
	if job.Status != models.JobWaiting || job.Prompt != "" || job.FullPrompt != "" || *job.SourceName != "Mug.jpg" {
		t.Fatalf("job = %+v", job)
	}
	if f.worker.RunNext(ctx) {
		t.Fatal("a cutout waiting for its image was run")
	}
	if _, err := f.jobs.PutSource(ctx, owner, job.ID, strings.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	if !f.worker.RunNext(ctx) {
		t.Fatal("no job was run")
	}
	// The image goes to the provider as it was handed over, not through
	// FFmpeg.
	if len(f.sound.in) != 0 || len(f.cutout.sources) != 1 || f.cutout.sources[0] != content || f.cutout.got[0].Prompt != "" {
		t.Fatalf("sound %v, sent %+v with %q", f.sound.in, f.cutout.got, f.cutout.sources)
	}
	if _, err := os.Stat(f.sources.Path(job.ID)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the handed-over image outlived the job's run")
	}
	done := f.job(t, job.ID)
	if done.Status != models.JobDone || *done.ContentType != "image/png" || *done.SizeBytes != int64(len("CUTOUT PNG")) {
		t.Fatalf("job = %+v", done)
	}
	list, total, err := f.jobs.List(ctx, viewer, brandID, repositories.JobFilter{Kind: models.KindCutout, Sort: "-created_at", Page: repositories.Page{Page: 1, PerPage: 20}})
	if err != nil || total != 1 || list[0].ID != job.ID {
		t.Fatalf("list = %v (%d), %v", list, total, err)
	}

	// A prompt is refused by the database too, not only by the service.
	bad := *done
	bad.ID = uuid.Must(uuid.NewV7())
	bad.Prompt = "keep the mug"
	if err := f.db.Create(&bad).Error; err == nil {
		t.Fatal("the database took a cutout with a prompt")
	}
}
