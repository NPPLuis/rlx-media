package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/providers"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/storage"
)

// Settings of the workers.
const (
	// pollInterval is how often an idle worker looks for queued jobs, in
	// case a wake-up was missed.
	pollInterval = 5 * time.Second
	// cleanupInterval is how often the results of deleted jobs are removed.
	cleanupInterval = 10 * time.Minute
	// progressInterval is the least time between two progress writes.
	progressInterval = time.Second
	// MaxResultBytes caps a generated file.
	MaxResultBytes = 512 << 20
)

// Reasons a failed job gives, in words for the person who asked.
const (
	reasonFailed     = "The provider could not generate this."
	reasonTimedOut   = "The generation took too long and was stopped."
	reasonTooLarge   = "The provider returned a file larger than 512 MB."
	reasonRestarted  = "The service restarted while this was being generated. Start it again."
	reasonUnprovided = "This kind of generation is no longer configured."
)

// Worker runs queued jobs, one at a time per Run.
type Worker struct {
	store     *repositories.Store
	files     *storage.Results
	providers *providers.Set
	queue     *Queue
	timeout   time.Duration
}

// NewWorker builds a worker. timeout caps one generation.
func NewWorker(store *repositories.Store, files *storage.Results, set *providers.Set, queue *Queue, timeout time.Duration) *Worker {
	return &Worker{store: store, files: files, providers: set, queue: queue, timeout: timeout}
}

// Recover fails the jobs that were running when the service stopped. Call
// it once at startup, before any Run; with one instance of the service,
// nothing else can be running then. They are not run again on their own,
// since every run is a paid call to the provider.
func (w *Worker) Recover(ctx context.Context) error {
	now := time.Now().UTC().Truncate(time.Microsecond)
	return w.store.Transaction(ctx, func(tx *repositories.Store) error {
		failed, err := tx.Jobs.FailRunning(ctx, reasonRestarted, now)
		if err != nil {
			return err
		}
		if len(failed) > 0 {
			slog.Info("failed jobs interrupted by a restart", "count", len(failed))
		}
		for i := range failed {
			if err := emitJob(ctx, tx, events.TypeJobFinished, &failed[i], now); err != nil {
				return err
			}
		}
		return nil
	})
}

// Run runs queued jobs until the context ends.
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()
	for {
		for ctx.Err() == nil && w.RunNext(ctx) {
		}
		select {
		case <-ctx.Done():
			return
		case <-w.queue.Ready():
		case <-ticker.C:
		}
	}
}

// RunNext runs the oldest queued job and reports whether there was one.
func (w *Worker) RunNext(ctx context.Context) bool {
	job, err := w.store.Jobs.Claim(ctx, time.Now().UTC())
	if errors.Is(err, repositories.ErrNotFound) {
		return false
	}
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("could not take a job from the queue", "error", err)
		}
		return false
	}
	w.run(ctx, job)
	return true
}

var errTimedOut = errors.New("the generation timed out")

func (w *Worker) run(ctx context.Context, job *models.Job) {
	log := slog.With("job", job.ID, "kind", job.Kind, "provider", job.Provider)
	provider, ok := w.providers.Get(job.Kind)
	if !ok || provider.Name != job.Provider {
		w.finish(ctx, job.ID, &providers.Error{Reason: reasonUnprovided}, "", 0)
		return
	}

	runCtx, cancel := context.WithTimeout(ctx, w.timeout)
	defer cancel()
	var deleted bool
	last := time.Time{}
	started := time.Now()
	result, err := provider.Generate(runCtx, providers.Request{Kind: job.Kind, Prompt: job.FullPrompt, Options: job.Options}, func(p float64) {
		if time.Since(last) < progressInterval {
			return
		}
		last = time.Now()
		if err := w.store.Jobs.SetProgress(ctx, job.ID, min(0.99, max(0, p))); errors.Is(err, repositories.ErrStale) {
			// Deleted while running.
			deleted = true
			cancel()
		}
	})
	var size int64
	contentType := ""
	if err == nil {
		contentType = result.ContentType
		size, err = w.files.Write(job.ID, result.Body, MaxResultBytes)
		result.Body.Close()
		if errors.Is(err, storage.ErrTooLarge) {
			err = &providers.Error{Reason: reasonTooLarge, Err: err}
		}
	}
	switch {
	case ctx.Err() != nil:
		// The service is stopping; Recover fails the job on the next start.
		log.Info("generation interrupted by shutdown")
		_ = w.files.Remove(job.ID)
		return
	case deleted:
		log.Info("generation abandoned, the job was deleted")
		_ = w.files.Remove(job.ID)
		return
	case err != nil && errors.Is(runCtx.Err(), context.DeadlineExceeded):
		err = &providers.Error{Reason: reasonTimedOut, Err: fmt.Errorf("%w after %s", errTimedOut, w.timeout)}
	}
	if err != nil {
		log.Error("generation failed", "error", err)
	} else {
		log.Info("generation done", "took", time.Since(started).Round(time.Millisecond), "bytes", size)
	}
	w.finish(ctx, job.ID, err, contentType, size)
}

// finish records the end of a job: done when genErr is nil, failed
// otherwise.
func (w *Worker) finish(ctx context.Context, id uuid.UUID, genErr error, contentType string, size int64) {
	status := models.JobDone
	var reason, ct *string
	var sz *int64
	if genErr != nil {
		status = models.JobFailed
		msg := providers.Reason(genErr, reasonFailed)
		reason = &msg
		_ = w.files.Remove(id)
	} else {
		ct, sz = &contentType, &size
	}
	err := w.store.Transaction(ctx, func(tx *repositories.Store) error {
		job, err := tx.Jobs.Finish(ctx, id, status, ct, sz, reason, time.Now().UTC().Truncate(time.Microsecond))
		if err != nil {
			return err
		}
		return emitJob(ctx, tx, events.TypeJobFinished, job, *job.FinishedAt)
	})
	if errors.Is(err, repositories.ErrStale) {
		// Deleted meanwhile.
		_ = w.files.Remove(id)
		return
	}
	if err != nil {
		slog.Error("could not record the end of a job", "job", id, "error", err)
	}
}

// Cleanup removes the results of jobs that no longer exist, such as those
// deleted with their brand.
func (w *Worker) Cleanup(ctx context.Context) error {
	// A file younger than a minute may belong to a job whose transaction has
	// not committed yet.
	ids, err := w.files.Older(time.Now().Add(-time.Minute))
	if err != nil {
		return err
	}
	existing, err := w.store.Jobs.Existing(ctx, ids)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if existing[id] {
			continue
		}
		if err := w.files.Remove(id); err != nil {
			slog.Warn("could not remove the result of a gone job", "job", id, "error", err)
		}
	}
	return nil
}

// RunCleanup runs Cleanup now and then every cleanupInterval until the
// context ends.
func (w *Worker) RunCleanup(ctx context.Context) {
	ticker := time.NewTicker(cleanupInterval)
	defer ticker.Stop()
	for {
		if err := w.Cleanup(ctx); err != nil && ctx.Err() == nil {
			slog.Error("result cleanup failed", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
