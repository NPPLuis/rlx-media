package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/services"
)

type restoreRequest struct {
	// Version is the project version the client last saw.
	Version int `json:"version" binding:"required,min=1"`
}

// versionSummary is a version as it appears in a listing, without its
// timeline.
type versionSummary struct {
	ID           uuid.UUID `json:"id"`
	ProjectID    uuid.UUID `json:"project_id"`
	Version      int       `json:"version"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	FPS          int       `json:"fps"`
	Duration     int64     `json:"duration"`
	SavedBy      uuid.UUID `json:"saved_by"`
	RestoredFrom *int      `json:"restored_from"`
	CreatedAt    time.Time `json:"created_at"`
	SavedAt      time.Time `json:"saved_at"`
}

func newVersionSummary(v *models.ProjectVersion) versionSummary {
	return versionSummary{
		ID:           v.ID,
		ProjectID:    v.ProjectID,
		Version:      v.Version,
		Width:        v.Width,
		Height:       v.Height,
		FPS:          v.FPS,
		Duration:     v.Duration,
		SavedBy:      v.SavedBy,
		RestoredFrom: v.RestoredFrom,
		CreatedAt:    v.CreatedAt,
		SavedAt:      v.SavedAt,
	}
}

// versionView is one version with its timeline.
type versionView struct {
	versionSummary
	Document json.RawMessage `json:"document"`
}

func (h *Handler) listVersions(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrProjectNotFound)
	if !ok {
		return
	}
	page, ok := pageQuery(c)
	if !ok {
		return
	}
	versions, total, err := h.projects.ListVersions(c.Request.Context(), caller(c), id, page)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]versionSummary, len(versions))
	for i := range versions {
		data[i] = newVersionSummary(&versions[i])
	}
	listResponse(c, data, page, total)
}

func (h *Handler) getVersion(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrProjectNotFound)
	if !ok {
		return
	}
	versionID, ok := uuidParam(c, "versionId", services.ErrVersionNotFound)
	if !ok {
		return
	}
	v, err := h.projects.GetVersion(c.Request.Context(), caller(c), id, versionID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, versionView{versionSummary: newVersionSummary(v), Document: v.Document})
}

func (h *Handler) restoreVersion(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrProjectNotFound)
	if !ok {
		return
	}
	versionID, ok := uuidParam(c, "versionId", services.ErrVersionNotFound)
	if !ok {
		return
	}
	var req restoreRequest
	if !bind(c, &req) {
		return
	}
	project, err := h.projects.Restore(c.Request.Context(), caller(c), id, versionID, req.Version)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newProjectView(project))
}
