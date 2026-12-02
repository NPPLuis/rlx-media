package handlers

import (
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/services"
)

// exportView is an export as it appears in a listing.
type exportView struct {
	ID             uuid.UUID  `json:"id"`
	ProjectID      uuid.UUID  `json:"project_id"`
	BrandID        uuid.UUID  `json:"brand_id"`
	Name           string     `json:"name"`
	Width          int        `json:"width"`
	Height         int        `json:"height"`
	FPS            int        `json:"fps"`
	Duration       int64      `json:"duration"`
	ProjectVersion int        `json:"project_version"`
	Status         string     `json:"status"`
	Progress       float64    `json:"progress"`
	Error          *string    `json:"error"`
	SizeBytes      *int64     `json:"size_bytes"`
	ResourceID     *uuid.UUID `json:"resource_id"`
	CreatedBy      uuid.UUID  `json:"created_by"`
	CreatedAt      time.Time  `json:"created_at"`
	StartedAt      *time.Time `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`
}

// exportDetail is one export with the files it needs.
type exportDetail struct {
	exportView
	Sources []sourceView `json:"sources"`
}

// sourceView is a file an export needs.
type sourceView struct {
	ResourceID uuid.UUID `json:"resource_id"`
	SizeBytes  int64     `json:"size_bytes"`
	Received   bool      `json:"received"`
}

func newExportView(e *models.Export) exportView {
	return exportView{
		ID:             e.ID,
		ProjectID:      e.ProjectID,
		BrandID:        e.BrandID,
		Name:           e.Name,
		Width:          e.Width,
		Height:         e.Height,
		FPS:            e.FPS,
		Duration:       e.Duration,
		ProjectVersion: e.ProjectVersion,
		Status:         e.Status,
		// Stored as a real: keep the figure short.
		Progress:   float64(int(e.Progress*1000+0.5)) / 1000,
		Error:      e.Error,
		SizeBytes:  e.SizeBytes,
		ResourceID: e.ResourceID,
		CreatedBy:  e.CreatedBy,
		CreatedAt:  e.CreatedAt,
		StartedAt:  e.StartedAt,
		FinishedAt: e.FinishedAt,
	}
}

func newExportDetail(e *models.Export, sources []models.ExportSource) exportDetail {
	v := exportDetail{exportView: newExportView(e), Sources: make([]sourceView, len(sources))}
	for i, s := range sources {
		v.Sources[i] = sourceView{ResourceID: s.ResourceID, SizeBytes: s.SizeBytes, Received: s.ReceivedAt != nil}
	}
	return v
}

type createExportRequest struct {
	Version int `json:"version" binding:"required,min=1"`
}

type setResourceRequest struct {
	ResourceID string `json:"resource_id" binding:"required,uuid"`
}

func (h *Handler) listExports(c *gin.Context) {
	projectID, ok := uuidParam(c, "id", services.ErrProjectNotFound)
	if !ok {
		return
	}
	filter := repositories.ExportFilter{Sort: c.DefaultQuery("sort", "-created_at")}
	if !repositories.ValidExportSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be created_at, optionally prefixed with - for descending")
		return
	}
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	exports, total, err := h.exports.List(c.Request.Context(), caller(c), projectID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]exportView, len(exports))
	for i := range exports {
		data[i] = newExportView(&exports[i])
	}
	listResponse(c, data, filter.Page, total)
}

func (h *Handler) createExport(c *gin.Context) {
	projectID, ok := uuidParam(c, "id", services.ErrProjectNotFound)
	if !ok {
		return
	}
	var req createExportRequest
	if !bind(c, &req) {
		return
	}
	export, sources, err := h.exports.Create(c.Request.Context(), caller(c), projectID, req.Version)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newExportDetail(export, sources))
}

func (h *Handler) getExport(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrExportNotFound)
	if !ok {
		return
	}
	export, sources, err := h.exports.Get(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newExportDetail(export, sources))
}

// putSource takes one source file as the raw request body. The size limit
// is the file's announced size, checked by the service, so this route is
// not under limitBody.
func (h *Handler) putSource(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrExportNotFound)
	if !ok {
		return
	}
	resourceID, ok := uuidParam(c, "resourceId", services.ErrSourceNotFound)
	if !ok {
		return
	}
	export, sources, err := h.exports.PutSource(c.Request.Context(), caller(c), id, resourceID, c.Request.Body)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newExportDetail(export, sources))
}

func (h *Handler) downloadExport(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrExportNotFound)
	if !ok {
		return
	}
	export, path, err := h.exports.File(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.Header("Content-Type", "video/mp4")
	// FileAttachment serves ranges and conditional requests too.
	c.FileAttachment(path, fileName(export.Name)+".mp4")
}

func (h *Handler) setExportResource(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrExportNotFound)
	if !ok {
		return
	}
	var req setResourceRequest
	if !bind(c, &req) {
		return
	}
	export, err := h.exports.SetResource(c.Request.Context(), caller(c), id, uuid.MustParse(req.ResourceID))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newExportView(export))
}

func (h *Handler) deleteExport(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrExportNotFound)
	if !ok {
		return
	}
	if err := h.exports.Delete(c.Request.Context(), caller(c), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// fileName makes a download name from a project name: control characters,
// path separators and quotes become spaces.
func fileName(name string) string {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || strings.ContainsRune(`/\"`, r) {
			return ' '
		}
		return r
	}, name)
	clean = strings.Join(strings.Fields(clean), " ")
	if clean == "" || clean == "." || clean == ".." {
		return "video"
	}
	return clean
}
