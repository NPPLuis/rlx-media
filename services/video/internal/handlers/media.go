package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/services"
)

// mediaView is a file the editor can put on a timeline.
type mediaView struct {
	ID           uuid.UUID `json:"id"`
	BrandID      uuid.UUID `json:"brand_id"`
	Name         string    `json:"name"`
	ContentType  string    `json:"content_type"`
	Kind         string    `json:"kind"`
	SizeBytes    int64     `json:"size_bytes"`
	DurationMS   *int64    `json:"duration_ms"`
	Width        *int      `json:"width"`
	Height       *int      `json:"height"`
	HasVideo     *bool     `json:"has_video"`
	HasAudio     *bool     `json:"has_audio"`
	HasThumbnail bool      `json:"has_thumbnail"`
	AddedAt      time.Time `json:"added_at"`
}

func newMediaView(m *models.Media) mediaView {
	return mediaView{
		ID:           m.ResourceID,
		BrandID:      m.BrandID,
		Name:         m.Name,
		ContentType:  m.ContentType,
		Kind:         m.Kind,
		SizeBytes:    m.SizeBytes,
		DurationMS:   m.DurationMS,
		Width:        m.Width,
		Height:       m.Height,
		HasVideo:     m.HasVideo,
		HasAudio:     m.HasAudio,
		HasThumbnail: m.HasThumbnail,
		AddedAt:      m.AddedAt,
	}
}

func (h *Handler) listMedia(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	filter := repositories.MediaFilter{
		Query: strings.TrimSpace(c.Query("q")),
		Kind:  c.Query("kind"),
		Sort:  c.DefaultQuery("sort", "-added_at"),
	}
	switch filter.Kind {
	case "", models.MediaVideo, models.MediaAudio, models.MediaImage:
	default:
		respondError(c, http.StatusBadRequest, "invalid_query", "kind must be one of video, audio, image")
		return
	}
	if !repositories.ValidMediaSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of name, added_at, duration, size_bytes, optionally prefixed with - for descending")
		return
	}
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	media, total, err := h.media.List(c.Request.Context(), caller(c), brandID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]mediaView, len(media))
	for i := range media {
		data[i] = newMediaView(&media[i])
	}
	listResponse(c, data, filter.Page, total)
}
