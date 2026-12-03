package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/services"
)

type restoreRequest struct {
	// Version is the design version the client last saw.
	Version int `json:"version" binding:"required,min=1"`
}

// versionSummary is a version as it appears in a listing, without its
// document.
type versionSummary struct {
	ID           uuid.UUID `json:"id"`
	DesignID     uuid.UUID `json:"design_id"`
	Version      int       `json:"version"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	SavedBy      uuid.UUID `json:"saved_by"`
	RestoredFrom *int      `json:"restored_from"`
	CreatedAt    time.Time `json:"created_at"`
	SavedAt      time.Time `json:"saved_at"`
}

func newVersionSummary(v *models.DesignVersion) versionSummary {
	return versionSummary{
		ID:           v.ID,
		DesignID:     v.DesignID,
		Version:      v.Version,
		Width:        v.Width,
		Height:       v.Height,
		SavedBy:      v.SavedBy,
		RestoredFrom: v.RestoredFrom,
		CreatedAt:    v.CreatedAt,
		SavedAt:      v.SavedAt,
	}
}

// versionView is one version with its document.
type versionView struct {
	versionSummary
	Document json.RawMessage `json:"document"`
}

func (h *Handler) listVersions(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrDesignNotFound)
	if !ok {
		return
	}
	page, ok := pageQuery(c)
	if !ok {
		return
	}
	versions, total, err := h.designs.ListVersions(c.Request.Context(), caller(c), id, page)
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
	id, ok := uuidParam(c, "id", services.ErrDesignNotFound)
	if !ok {
		return
	}
	versionID, ok := uuidParam(c, "versionId", services.ErrVersionNotFound)
	if !ok {
		return
	}
	v, err := h.designs.GetVersion(c.Request.Context(), caller(c), id, versionID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, versionView{versionSummary: newVersionSummary(v), Document: v.Document})
}

func (h *Handler) restoreVersion(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrDesignNotFound)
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
	design, err := h.designs.Restore(c.Request.Context(), caller(c), id, versionID, req.Version)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newDesignView(design))
}
