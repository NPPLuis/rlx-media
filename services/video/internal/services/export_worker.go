package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/render"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/storage"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/timeline"
)

// Renderer renders a job to its output file, reporting how many
// milliseconds of the video are done. render.Renderer is the real one.
type Renderer interface {
	Render(ctx context.Context, job render.Job, progress func(done int64)) error
}

// Settings of the export workers.
const (
	// pollInterval is how often an idle worker looks for queued exports,
	// in case a wake-up was missed.
	pollInterval = 5 * time.Second
	// cleanupInterval is how often waiting exports are expired and the
	// files of deleted exports removed.
	cleanupInterval = 10 * time.Minute
	// WaitingLimit is how long an export waits for its files.
	WaitingLimit = time.Hour
	// progressInterval is the least time between two progress writes.
	progressInterval = time.Second
)

// Reasons a failed export gives, in words for the person who asked.
const (
	reasonNotHandedOver = "The files were not handed over in time."
	reasonRenderFailed  = "FFmpeg could not render this video."
	reasonTimedOut      = "The render took too long and was stopped."
)

// ExportWorker renders queued exports, one at a time per Run.
type ExportWorker struct {
	store    *repositories.Store
	files    *storage.Exports
	renderer Renderer
	fonts    render.Fonts
	queue    *Queue
	timeout  time.Duration
	// waitingLimit is how long an export waits for its files.
	waitingLimit time.Duration
}

// NewExportWorker builds a worker. timeout caps one render.
func NewExportWorker(store *repositories.Store, files *storage.Exports, renderer Renderer, fonts render.Fonts, queue *Queue, timeout time.Duration) *ExportWorker {
	return &ExportWorker{store: store, files: files, renderer: renderer, fonts: fonts, queue: queue, timeout: timeout, waitingLimit: WaitingLimit}
}

// Recover puts the exports that were rendering when the service stopped
// back in the queue. Call it once at startup, before any Run; with one
// instance of the service, nothing else can be rendering then.
func (w *ExportWorker) Recover(ctx context.Context) error {
	n, err := w.store.Exports.Requeue(ctx)
	if n > 0 {
		slog.Info("requeued interrupted exports", "count", n)
	}
	return err
}

// Run renders queued exports until the context ends.
func (w *ExportWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		for ctx.Err() == nil && w.RenderNext(ctx) {
		}
		select {
		case <-ctx.Done():
			return
		case <-w.queue.Ready():
		case <-ticker.C:
		}
	}
}

// RenderNext renders the oldest queued export and reports whether there was
// one.
func (w *ExportWorker) RenderNext(ctx context.Context) bool {
	export, err := w.store.Exports.Claim(ctx, time.Now().UTC())
	if errors.Is(err, repositories.ErrNotFound) {
		return false
	}
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("could not take an export from the queue", "error", err)
		}
		return false
	}
	w.render(ctx, export)
	return true
}

func (w *ExportWorker) render(ctx context.Context, export *models.Export) {
	log := slog.With("export", export.ID, "project", export.ProjectID)
	job, err := w.job(ctx, export)
	if err != nil {
		log.Error("could not prepare the render", "error", err)
		w.finish(ctx, export.ID, err)
		return
	}

	renderCtx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	var deleted bool
	last := time.Time{}
	started := time.Now()
	err = w.renderer.Render(renderCtx, *job, func(done int64) {
		if time.Since(last) < progressInterval {
			return
		}
		last = time.Now()
		progress := min(0.99, max(0, float64(done)/float64(export.Duration)))
		if err := w.store.Exports.SetProgress(ctx, export.ID, progress); errors.Is(err, repositories.ErrStale) {
			// Deleted while rendering.
			deleted = true
			cancel()
		}
	})
	_ = w.files.RemoveSources(export.ID)
	switch {
	case ctx.Err() != nil:
		// The service is stopping; the export is requeued on the next start.
		log.Info("render interrupted by shutdown")
		return
	case deleted:
		log.Info("render stopped, the export was deleted")
		_ = w.files.Remove(export.ID)
		return
	case errors.Is(renderCtx.Err(), context.DeadlineExceeded):
		err = fmt.Errorf("%w: took longer than %s", errTimedOut, w.timeout)
	}
	if err != nil {
		log.Error("render failed", "error", err)
	} else {
		log.Info("render done", "took", time.Since(started).Round(time.Millisecond))
	}
	w.finish(ctx, export.ID, err)
}

var errTimedOut = errors.New("the render timed out")

// job prepares the render of an export from its stored timeline and the
// files handed over for it.
func (w *ExportWorker) job(ctx context.Context, export *models.Export) (*render.Job, error) {
	doc, _, problems := timeline.Parse(export.Document)
	if problems != nil {
		return nil, fmt.Errorf("stored timeline breaks the rules: %v", problems)
	}
	sources, err := w.store.Exports.Sources(ctx, export.ID)
	if err != nil {
		return nil, err
	}
	files := make(map[string]render.Source, len(sources))
	for _, src := range sources {
		if src.ReceivedAt == nil {
			return nil, fmt.Errorf("source %s was never handed over", src.ResourceID)
		}
		files[src.ResourceID.String()] = render.Source{Path: storage.SourceName(src.ResourceID), HasAudio: src.HasAudio}
	}
	if err := os.MkdirAll(w.files.Dir(export.ID), 0o750); err != nil {
		return nil, err
	}
	return &render.Job{
		Width:    export.Width,
		Height:   export.Height,
		FPS:      export.FPS,
		Duration: export.Duration,
		Document: doc,
		Sources:  files,
		Fonts:    w.fonts,
		Dir:      w.files.Dir(export.ID),
		Output:   storage.OutputName,
	}, nil
}

// finish records the end of a render: done when renderErr is nil, failed
// otherwise.
func (w *ExportWorker) finish(ctx context.Context, id uuid.UUID, renderErr error) {
	status, reason := models.ExportDone, (*string)(nil)
	var size *int64
	if renderErr == nil {
		info, err := os.Stat(w.files.OutputPath(id))
		if err != nil {
			renderErr = err
		} else {
			n := info.Size()
			size = &n
		}
	}
	if renderErr != nil {
		status = models.ExportFailed
		msg := reasonRenderFailed
		if errors.Is(renderErr, errTimedOut) {
			msg = reasonTimedOut
		}
		reason = &msg
		_ = os.Remove(w.files.OutputPath(id))
	}
	err := w.store.Transaction(ctx, func(tx *repositories.Store) error {
		export, err := tx.Exports.Finish(ctx, id, status, size, reason, time.Now().UTC().Truncate(time.Microsecond))
		if err != nil {
			return err
		}
		return emitExport(ctx, tx, events.TypeExportFinished, export, *export.FinishedAt)
	})
	if errors.Is(err, repositories.ErrStale) {
		// Deleted meanwhile.
		_ = w.files.Remove(id)
		return
	}
	if err != nil {
		slog.Error("could not record the end of a render", "export", id, "error", err)
	}
}

// Cleanup fails the exports that waited too long for their files and
// removes the files of exports that no longer exist, such as those deleted
// with their project or brand.
func (w *ExportWorker) Cleanup(ctx context.Context) error {
	now := time.Now().UTC().Truncate(time.Microsecond)
	err := w.store.Transaction(ctx, func(tx *repositories.Store) error {
		failed, err := tx.Exports.FailWaiting(ctx, now.Add(-w.waitingLimit), reasonNotHandedOver, now)
		if err != nil {
			return err
		}
		for i := range failed {
			if err := emitExport(ctx, tx, events.TypeExportFinished, &failed[i], now); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	// A directory younger than a minute may belong to an export whose
	// transaction has not committed yet.
	ids, err := w.files.Older(now.Add(-time.Minute))
	if err != nil {
		return err
	}
	existing, err := w.store.Exports.Existing(ctx, ids)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if existing[id] {
			continue
		}
		if err := w.files.Remove(id); err != nil {
			slog.Warn("could not remove the files of a gone export", "export", id, "error", err)
		}
	}
	return nil
}

// RunCleanup runs Cleanup now and then every cleanupInterval until the
// context ends.
func (w *ExportWorker) RunCleanup(ctx context.Context) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		if err := w.Cleanup(ctx); err != nil && ctx.Err() == nil {
			slog.Error("export cleanup failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
