package services

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/storage"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/timeline"
)

// ExportService manages the exports of projects to video files. The render
// itself is done by the ExportWorker.
//
// The source files live in the brands service, which this service cannot
// reach. An export therefore starts as waiting: the web app, which holds the
// caller's session, reads each file from the brands service and hands it
// over with PutSource. Once all are in, the export is queued for a worker.
type ExportService struct {
	store *repositories.Store
	files *storage.Exports
	queue *Queue
}

// NewExportService builds the service. queue wakes the workers when an
// export is ready.
func NewExportService(store *repositories.Store, files *storage.Exports, queue *Queue) *ExportService {
	return &ExportService{store: store, files: files, queue: queue}
}

// Queue tells idle workers that an export is ready, so they need not wait
// for their next look at the database.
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

// Ready is signalled when an export is ready.
func (q *Queue) Ready() <-chan struct{} { return q.ready }

// Create starts an export of the project as it is at version, which must
// be the project's current version. Editors and owners may. It returns the
// export and the files to hand over.
func (s *ExportService) Create(ctx context.Context, caller Caller, projectID uuid.UUID, version int) (*models.Export, []models.ExportSource, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, nil, err
	}
	var export *models.Export
	var sources []models.ExportSource
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		// The lock keeps two exports of one project from starting at once.
		project, err := tx.Projects.FindForUpdate(ctx, projectID)
		if err != nil {
			return projectErr(err)
		}
		if _, err := access(ctx, tx, caller, project.BrandID, models.RoleEditor, ErrProjectNotFound); err != nil {
			return err
		}
		if project.Version != version {
			return ErrVersionConflict
		}
		if project.Duration == 0 {
			return &DocumentError{Fields: map[string]string{"document": "has nothing to export"}}
		}
		doc, _, err := checkDocument(project.Document)
		if err != nil {
			return err
		}
		// The files may have been deleted since the last save.
		if err := checkSources(ctx, tx, project.BrandID, doc); err != nil {
			return err
		}
		busy, err := tx.Exports.Unfinished(ctx, projectID)
		if err != nil {
			return err
		}
		if busy {
			return ErrExportUnfinished
		}
		found, err := tx.Media.FindForBrand(ctx, project.BrandID, timeline.ResourceIDs(doc))
		if err != nil {
			return err
		}
		for _, rid := range timeline.ResourceIDs(doc) {
			m := found[rid]
			sources = append(sources, models.ExportSource{ExportID: id, ResourceID: rid, SizeBytes: m.SizeBytes, HasAudio: isTrue(m.HasAudio)})
		}
		status := models.ExportWaiting
		if len(sources) == 0 {
			// Only texts: nothing to hand over.
			status = models.ExportQueued
		}
		now := time.Now().UTC().Truncate(time.Microsecond)
		export = &models.Export{
			ID:             id,
			ProjectID:      project.ID,
			BrandID:        project.BrandID,
			Name:           project.Name,
			Width:          project.Width,
			Height:         project.Height,
			FPS:            project.FPS,
			Duration:       project.Duration,
			Document:       project.Document,
			ProjectVersion: project.Version,
			Status:         status,
			CreatedBy:      caller.ID,
			CreatedAt:      now,
		}
		if err := tx.Exports.Create(ctx, export, sources); err != nil {
			return err
		}
		return emitExport(ctx, tx, events.TypeExportCreated, export, now)
	})
	if err != nil {
		return nil, nil, err
	}
	if export.Status == models.ExportQueued {
		s.queue.Notify()
	}
	return export, sources, nil
}

// List returns one page of the project's exports. Any member may.
func (s *ExportService) List(ctx context.Context, caller Caller, projectID uuid.UUID, filter repositories.ExportFilter) ([]models.Export, int64, error) {
	project, err := s.store.Projects.Find(ctx, projectID)
	if err != nil {
		return nil, 0, projectErr(err)
	}
	if _, err := access(ctx, s.store, caller, project.BrandID, models.RoleViewer, ErrProjectNotFound); err != nil {
		return nil, 0, err
	}
	return s.store.Exports.List(ctx, projectID, filter)
}

// Get returns an export and the files it needs. Any member may.
func (s *ExportService) Get(ctx context.Context, caller Caller, id uuid.UUID) (*models.Export, []models.ExportSource, error) {
	export, err := s.find(ctx, caller, id, models.RoleViewer)
	if err != nil {
		return nil, nil, err
	}
	sources, err := s.store.Exports.Sources(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	return export, sources, nil
}

// PutSource stores one of the files a waiting export needs, read from body.
// The file must have the size the brands service announced. When it was the
// last one missing, the export is queued. Editors and owners may.
func (s *ExportService) PutSource(ctx context.Context, caller Caller, id, resourceID uuid.UUID, body io.Reader) (*models.Export, []models.ExportSource, error) {
	export, err := s.find(ctx, caller, id, models.RoleEditor)
	if err != nil {
		return nil, nil, err
	}
	if export.Status != models.ExportWaiting {
		return nil, nil, ErrExportNotWaiting
	}
	sources, err := s.store.Exports.Sources(ctx, id)
	if err != nil {
		return nil, nil, err
	}
	var size int64 = -1
	for _, src := range sources {
		if src.ResourceID == resourceID {
			size = src.SizeBytes
		}
	}
	if size < 0 {
		return nil, nil, ErrSourceNotFound
	}
	// The upload is written outside the transaction, so a slow one holds no
	// lock; the status is checked again below.
	if err := s.files.WriteSource(id, resourceID, body, size); err != nil {
		if errors.Is(err, storage.ErrSize) {
			return nil, nil, ErrSourceSize
		}
		return nil, nil, err
	}
	queued := false
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		export, err := tx.Exports.FindForUpdate(ctx, id)
		if err != nil {
			return exportErr(err)
		}
		if export.Status != models.ExportWaiting {
			return ErrExportNotWaiting
		}
		missing, err := tx.Exports.MarkReceived(ctx, id, resourceID, time.Now().UTC())
		if err != nil {
			return err
		}
		if missing > 0 {
			return nil
		}
		queued = true
		return tx.Exports.SetStatus(ctx, id, models.ExportWaiting, models.ExportQueued)
	})
	if err != nil {
		return nil, nil, err
	}
	if queued {
		s.queue.Notify()
	}
	return s.Get(ctx, caller, id)
}

// File returns a finished export and the path of its video. Any member may.
func (s *ExportService) File(ctx context.Context, caller Caller, id uuid.UUID) (*models.Export, string, error) {
	export, err := s.find(ctx, caller, id, models.RoleViewer)
	if err != nil {
		return nil, "", err
	}
	if export.Status != models.ExportDone {
		return nil, "", ErrExportNotDone
	}
	return export, s.files.OutputPath(id), nil
}

// SetResource records the brands file a finished export was saved as. The
// web app saves the video to the brand's files and then calls this; a second
// save of the same export gets ErrAlreadySaved. Editors and owners may.
func (s *ExportService) SetResource(ctx context.Context, caller Caller, id, resourceID uuid.UUID) (*models.Export, error) {
	var saved *models.Export
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		export, err := tx.Exports.FindForUpdate(ctx, id)
		if err != nil {
			return exportErr(err)
		}
		if _, err := access(ctx, tx, caller, export.BrandID, models.RoleEditor, ErrExportNotFound); err != nil {
			return err
		}
		if export.Status != models.ExportDone {
			return ErrExportNotDone
		}
		if err := tx.Exports.SetResource(ctx, id, resourceID); err != nil {
			if errors.Is(err, repositories.ErrStale) {
				return ErrAlreadySaved
			}
			return err
		}
		export.ResourceID = &resourceID
		saved = export
		return emitExport(ctx, tx, events.TypeExportSaved, export, time.Now().UTC())
	})
	return saved, err
}

// Delete removes an export and its files. A render in progress stops at its
// next progress report. Editors and owners may.
func (s *ExportService) Delete(ctx context.Context, caller Caller, id uuid.UUID) error {
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		export, err := tx.Exports.FindForUpdate(ctx, id)
		if err != nil {
			return exportErr(err)
		}
		if _, err := access(ctx, tx, caller, export.BrandID, models.RoleEditor, ErrExportNotFound); err != nil {
			return err
		}
		if err := tx.Exports.Delete(ctx, id); err != nil {
			return exportErr(err)
		}
		return emitExport(ctx, tx, events.TypeExportDeleted, export, time.Now().UTC())
	})
	if err != nil {
		return err
	}
	if err := s.files.Remove(id); err != nil {
		// The cleanup removes what is left of exports that are gone.
		slog.Warn("could not remove the files of a deleted export", "export", id, "error", err)
	}
	return nil
}

// find loads an export the caller holds at least need on.
func (s *ExportService) find(ctx context.Context, caller Caller, id uuid.UUID, need string) (*models.Export, error) {
	export, err := s.store.Exports.Find(ctx, id)
	if err != nil {
		return nil, exportErr(err)
	}
	if _, err := access(ctx, s.store, caller, export.BrandID, need, ErrExportNotFound); err != nil {
		return nil, err
	}
	return export, nil
}

func emitExport(ctx context.Context, tx *repositories.Store, eventType string, export *models.Export, at time.Time) error {
	event, err := events.ExportChanged(eventType, export, at)
	if err != nil {
		return err
	}
	return tx.Outbox.Create(ctx, event)
}

func exportErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrExportNotFound
	}
	return err
}

func isTrue(b *bool) bool { return b != nil && *b }
