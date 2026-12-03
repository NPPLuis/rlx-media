package services

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/prompts"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/providers"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/storage"
)

// Limits of a job's request.
const (
	// MaxPromptRunes caps the prompt of an image or a video.
	MaxPromptRunes = 2000
	// MaxVoiceRunes caps the text a voice reads.
	MaxVoiceRunes = 4096
	// MaxSubtitleRunes caps the words a subtitle job is told to spell
	// right; a transcription provider reads only a short prompt.
	MaxSubtitleRunes = 500
	// MaxSourceBytes caps the file a subtitle job transcribes.
	MaxSourceBytes = 512 << 20
	// MaxCutoutSourceBytes caps the image a cutout job removes the
	// background of, below the 22 MB remove.bg takes.
	MaxCutoutSourceBytes = 20 << 20
	// MaxSourceNameBytes caps the name of that file, as the brands service
	// does.
	MaxSourceNameBytes = 255
)

// Settings each kind accepts.
var (
	ImageSizes        = []string{"square", "portrait", "landscape"}
	VideoOrientations = []string{"landscape", "portrait"}
	VideoSeconds      = []int{4, 8, 12}
	SubtitleFormats   = []string{"srt", "vtt"}
)

// languageCode is an ISO 639-1 code.
var languageCode = regexp.MustCompile(`^[a-z]{2}$`)

// JobService starts generation jobs and hands out their results. The
// generation itself is done by the Worker.
//
// The results are kept here. The web app, which holds the caller's session,
// saves a result to the brand's files in the brands service and records
// that with SetResource. A subtitle job transcribes a brand's file and a
// cutout job removes the background of a brand's image; the web app hands
// those files over the same way with PutSource.
type JobService struct {
	store     *repositories.Store
	files     *storage.Results
	sources   *storage.Results
	providers *providers.Set
	queue     *Queue
}

// NewJobService builds the service. files holds the results and sources the
// files handed over to be transcribed. queue wakes the workers when a job is
// queued.
func NewJobService(store *repositories.Store, files, sources *storage.Results, set *providers.Set, queue *Queue) *JobService {
	return &JobService{store: store, files: files, sources: sources, providers: set, queue: queue}
}

// Queue tells idle workers that a job is ready, so they need not wait for
// their next look at the database.
type Queue struct {
	ready chan struct{}
}

// NewQueue builds a queue.
func NewQueue() *Queue {
	return &Queue{ready: make(chan struct{}, 1)}
}

// Notify wakes one idle worker, if any is waiting.
func (q *Queue) Notify() {
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

// Ready is signalled when a job is ready.
func (q *Queue) Ready() <-chan struct{} { return q.ready }

// Capability says whether a kind of generation is configured and with what.
type Capability struct {
	Kind       string
	Configured bool
	Provider   string
	// Voices are the voices a voice job may use.
	Voices []string
	// Formats are the formats subtitles can be made in.
	Formats []string
}

// Capabilities lists every kind of generation and whether it is configured.
// Anyone signed in may ask.
func (s *JobService) Capabilities() []Capability {
	out := make([]Capability, len(models.Kinds))
	for i, kind := range models.Kinds {
		p, ok := s.providers.Get(kind)
		out[i] = Capability{Kind: kind, Configured: ok, Provider: p.Name}
		if ok && kind == models.KindVoice {
			out[i].Voices = s.providers.Voices()
		}
		if ok && kind == models.KindSubtitles {
			out[i].Formats = SubtitleFormats
		}
	}
	return out
}

// NewJob is what a person asks to generate.
type NewJob struct {
	Kind    string
	Prompt  string
	Options models.JobOptions
	// Source is the brands file a subtitle job transcribes or a cutout job
	// cuts out.
	Source *Source
}

// Source describes a brands file a job works on, as the web app read it
// from the brands service.
type Source struct {
	ResourceID uuid.UUID
	Name       string
	SizeBytes  int64
}

// Create queues a job for the brand. A subtitle or cutout job waits for its
// file instead, until PutSource. Editors and owners may. A kind without a
// provider gets ErrNotConfigured.
func (s *JobService) Create(ctx context.Context, caller Caller, brandID uuid.UUID, req NewJob) (*models.Job, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleEditor, ErrBrandNotFound); err != nil {
		return nil, err
	}
	provider, ok := s.providers.Get(req.Kind)
	if !ok {
		return nil, ErrNotConfigured
	}
	options, err := s.checkJob(&req)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	var job *models.Job
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		brand, err := tx.Brands.Find(ctx, brandID)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrBrandNotFound
		}
		if err != nil {
			return err
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		job = &models.Job{
			ID:         id,
			BrandID:    brandID,
			Kind:       req.Kind,
			Prompt:     req.Prompt,
			FullPrompt: prompts.Compose(req.Kind, req.Prompt, brand),
			Options:    options,
			Provider:   provider.Name,
			Status:     models.JobQueued,
			CreatedBy:  caller.ID,
			CreatedAt:  now,
		}
		if models.HasSource(req.Kind) {
			job.Status = models.JobWaiting
			job.SourceResourceID = &req.Source.ResourceID
			job.SourceName = &req.Source.Name
			job.SourceSizeBytes = &req.Source.SizeBytes
		}
		if err := tx.Jobs.Create(ctx, job); err != nil {
			return err
		}
		return emitJob(ctx, tx, events.TypeJobCreated, job, now)
	})
	if err != nil {
		return nil, err
	}
	if job.Status == models.JobQueued {
		s.queue.Notify()
	}
	return job, nil
}

// PutSource stores the file a waiting subtitle or cutout job works on, read
// from body, and queues the job. The file must be exactly the size given when
// the job was made. Editors and owners may.
func (s *JobService) PutSource(ctx context.Context, caller Caller, id uuid.UUID, body io.Reader) (*models.Job, error) {
	job, err := s.find(ctx, caller, id, models.RoleEditor)
	if err != nil {
		return nil, err
	}
	if job.Status != models.JobWaiting {
		return nil, ErrJobNotWaiting
	}
	want := *job.SourceSizeBytes
	wrongSize := &ValidationError{Fields: map[string]string{"file": "must be exactly " + strconv.FormatInt(want, 10) + " bytes"}}
	n, err := s.sources.Write(id, body, want)
	switch {
	case errors.Is(err, storage.ErrTooLarge), errors.Is(err, storage.ErrEmpty):
		return nil, wrongSize
	case err != nil:
		return nil, err
	case n != want:
		_ = s.sources.Remove(id)
		return nil, wrongSize
	}
	var queued *models.Job
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		var err error
		queued, err = tx.Jobs.Queue(ctx, id)
		if errors.Is(err, repositories.ErrStale) {
			// Deleted, failed by the cleanup or queued by another call
			// meanwhile.
			if _, findErr := tx.Jobs.Find(ctx, id); errors.Is(findErr, repositories.ErrNotFound) {
				return ErrJobNotFound
			}
			return ErrJobNotWaiting
		}
		return err
	})
	if err != nil {
		if !errors.Is(err, ErrJobNotWaiting) {
			_ = s.sources.Remove(id)
		}
		return nil, err
	}
	s.queue.Notify()
	return queued, nil
}

// checkJob trims the prompt, checks it and the settings against the kind
// and fills in the defaults.
func (s *JobService) checkJob(req *NewJob) (models.JobOptions, error) {
	fields := map[string]string{}
	req.Prompt = strings.TrimSpace(req.Prompt)
	limit := MaxPromptRunes
	switch req.Kind {
	case models.KindVoice:
		limit = MaxVoiceRunes
	case models.KindSubtitles:
		limit = MaxSubtitleRunes
	}
	notFor := "does not apply to " + map[string]string{models.KindImage: "an image", models.KindVideo: "a video", models.KindVoice: "a voice", models.KindSubtitles: "subtitles", models.KindCutout: "a cutout"}[req.Kind]
	switch n := utf8.RuneCountInString(req.Prompt); {
	case req.Kind == models.KindCutout:
		if n > 0 {
			fields["prompt"] = notFor
		}
	case n == 0 && req.Kind != models.KindSubtitles:
		fields["prompt"] = "must not be blank"
	case n > limit:
		fields["prompt"] = "must be at most " + strconv.Itoa(limit) + " characters"
	}
	in, out := req.Options, models.JobOptions{}
	if req.Kind != models.KindSubtitles {
		rejectSet(fields, notFor, "format", in.Format != "", "language", in.Language != "")
	}
	if !models.HasSource(req.Kind) {
		rejectSet(fields, notFor, "source", req.Source != nil)
	}
	switch req.Kind {
	case models.KindImage:
		out.Size = orDefault(in.Size, ImageSizes[0])
		if !slices.Contains(ImageSizes, out.Size) {
			fields["size"] = "must be one of " + strings.Join(ImageSizes, ", ")
		}
		rejectSet(fields, notFor, "orientation", in.Orientation != "", "seconds", in.Seconds != 0, "voice", in.Voice != "")
	case models.KindVideo:
		out.Orientation = orDefault(in.Orientation, VideoOrientations[0])
		if !slices.Contains(VideoOrientations, out.Orientation) {
			fields["orientation"] = "must be one of " + strings.Join(VideoOrientations, ", ")
		}
		out.Seconds = in.Seconds
		if out.Seconds == 0 {
			out.Seconds = VideoSeconds[0]
		}
		if !slices.Contains(VideoSeconds, out.Seconds) {
			fields["seconds"] = "must be one of 4, 8, 12"
		}
		rejectSet(fields, notFor, "size", in.Size != "", "voice", in.Voice != "")
	case models.KindVoice:
		voices := s.providers.Voices()
		if len(voices) > 0 {
			out.Voice = orDefault(in.Voice, voices[0])
			if !slices.Contains(voices, out.Voice) {
				fields["voice"] = "must be one of " + strings.Join(voices, ", ")
			}
		} else {
			out.Voice = in.Voice
		}
		rejectSet(fields, notFor, "size", in.Size != "", "orientation", in.Orientation != "", "seconds", in.Seconds != 0)
	case models.KindSubtitles:
		out.Format = orDefault(in.Format, SubtitleFormats[0])
		if !slices.Contains(SubtitleFormats, out.Format) {
			fields["format"] = "must be one of " + strings.Join(SubtitleFormats, ", ")
		}
		out.Language = strings.ToLower(strings.TrimSpace(in.Language))
		if out.Language != "" && !languageCode.MatchString(out.Language) {
			fields["language"] = "must be a two-letter ISO 639-1 code, such as en"
		}
		checkSource(fields, req.Source, MaxSourceBytes)
		rejectSet(fields, notFor, "size", in.Size != "", "orientation", in.Orientation != "", "seconds", in.Seconds != 0, "voice", in.Voice != "")
	case models.KindCutout:
		checkSource(fields, req.Source, MaxCutoutSourceBytes)
		rejectSet(fields, notFor, "size", in.Size != "", "orientation", in.Orientation != "", "seconds", in.Seconds != 0, "voice", in.Voice != "")
	}
	if len(fields) > 0 {
		return out, &ValidationError{Fields: fields}
	}
	return out, nil
}

// checkSource checks the description of the file a job works on, trimming
// its name. maxBytes is the largest file the kind takes.
func checkSource(fields map[string]string, src *Source, maxBytes int64) {
	if src == nil {
		fields["source"] = "is required"
		return
	}
	src.Name = strings.TrimSpace(src.Name)
	switch {
	case src.Name == "":
		fields["source.name"] = "must not be blank"
	case len(src.Name) > MaxSourceNameBytes:
		fields["source.name"] = "must be at most " + strconv.Itoa(MaxSourceNameBytes) + " bytes"
	case !utf8.ValidString(src.Name) || strings.ContainsFunc(src.Name, unicode.IsControl):
		fields["source.name"] = "must be plain text"
	}
	if src.ResourceID == uuid.Nil {
		fields["source.resource_id"] = "is required"
	}
	if src.SizeBytes < 1 || src.SizeBytes > maxBytes {
		fields["source.size_bytes"] = "must be from 1 to " + strconv.FormatInt(maxBytes, 10) + " bytes"
	}
}

// rejectSet records notFor for each named setting that was given.
func rejectSet(fields map[string]string, notFor string, pairs ...any) {
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i+1].(bool) {
			fields[pairs[i].(string)] = notFor
		}
	}
}

func orDefault(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

// List returns one page of the brand's jobs. Any member may.
func (s *JobService) List(ctx context.Context, caller Caller, brandID uuid.UUID, filter repositories.JobFilter) ([]models.Job, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return nil, 0, err
	}
	return s.store.Jobs.List(ctx, brandID, filter)
}

// Get returns a job. Any member may.
func (s *JobService) Get(ctx context.Context, caller Caller, id uuid.UUID) (*models.Job, error) {
	return s.find(ctx, caller, id, models.RoleViewer)
}

// File returns a finished job and the path of its result. Any member may.
func (s *JobService) File(ctx context.Context, caller Caller, id uuid.UUID) (*models.Job, string, error) {
	job, err := s.find(ctx, caller, id, models.RoleViewer)
	if err != nil {
		return nil, "", err
	}
	if job.Status != models.JobDone {
		return nil, "", ErrJobNotDone
	}
	return job, s.files.Path(id), nil
}

// SetResource records the brands file a finished job's result was saved as.
// A second save gets ErrAlreadySaved. Editors and owners may.
func (s *JobService) SetResource(ctx context.Context, caller Caller, id, resourceID uuid.UUID) (*models.Job, error) {
	var saved *models.Job
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		job, err := tx.Jobs.FindForUpdate(ctx, id)
		if err != nil {
			return jobErr(err)
		}
		if _, err := access(ctx, tx, caller, job.BrandID, models.RoleEditor, ErrJobNotFound); err != nil {
			return err
		}
		if job.Status != models.JobDone {
			return ErrJobNotDone
		}
		if err := tx.Jobs.SetResource(ctx, id, resourceID); err != nil {
			if errors.Is(err, repositories.ErrStale) {
				return ErrAlreadySaved
			}
			return err
		}
		job.ResourceID = &resourceID
		saved = job
		return emitJob(ctx, tx, events.TypeJobSaved, job, time.Now().UTC())
	})
	return saved, err
}

// Delete removes a job and its result. A job still running is abandoned:
// its result is thrown away when the provider answers. Editors and owners
// may.
func (s *JobService) Delete(ctx context.Context, caller Caller, id uuid.UUID) error {
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		job, err := tx.Jobs.FindForUpdate(ctx, id)
		if err != nil {
			return jobErr(err)
		}
		if _, err := access(ctx, tx, caller, job.BrandID, models.RoleEditor, ErrJobNotFound); err != nil {
			return err
		}
		if err := tx.Jobs.Delete(ctx, id); err != nil {
			return jobErr(err)
		}
		return emitJob(ctx, tx, events.TypeJobDeleted, job, time.Now().UTC())
	})
	if err != nil {
		return err
	}
	for _, store := range []*storage.Results{s.files, s.sources} {
		if err := store.Remove(id); err != nil {
			// The cleanup removes what is left of jobs that are gone.
			slog.Warn("could not remove a file of a deleted job", "job", id, "error", err)
		}
	}
	return nil
}

// find loads a job the caller holds at least need on.
func (s *JobService) find(ctx context.Context, caller Caller, id uuid.UUID, need string) (*models.Job, error) {
	job, err := s.store.Jobs.Find(ctx, id)
	if err != nil {
		return nil, jobErr(err)
	}
	if _, err := access(ctx, s.store, caller, job.BrandID, need, ErrJobNotFound); err != nil {
		return nil, err
	}
	return job, nil
}

func emitJob(ctx context.Context, tx *repositories.Store, eventType string, job *models.Job, at time.Time) error {
	event, err := events.JobChanged(eventType, job, at)
	if err != nil {
		return err
	}
	return tx.Outbox.Create(ctx, event)
}

func jobErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrJobNotFound
	}
	return err
}
