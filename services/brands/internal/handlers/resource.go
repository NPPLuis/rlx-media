package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/services"
)

func (h *Handler) listResources(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	filter := repositories.ResourceFilter{
		Query: strings.TrimSpace(c.Query("q")),
		Sort:  c.DefaultQuery("sort", "-created_at"),
	}
	if !repositories.ValidResourceSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of name, created_at, size, optionally prefixed with - for descending")
		return
	}
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	rows, total, err := h.resources.List(c.Request.Context(), caller(c), brandID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]resourceView, len(rows))
	for i := range rows {
		data[i] = newResourceView(&rows[i])
	}
	listResponse(c, data, filter.Page, total)
}

func (h *Handler) uploadResource(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	content, filename, ok := h.filePart(c, h.maxUploadBytes)
	if !ok {
		return
	}
	resource, err := h.resources.Upload(c.Request.Context(), caller(c), brandID, filename, content)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newResourceView(resource))
}

func (h *Handler) downloadResource(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := resourceIDParam(c)
	if !ok {
		return
	}
	file, resource, err := h.resources.Open(c.Request.Context(), caller(c), brandID, id)
	if err != nil {
		fail(c, err)
		return
	}
	defer file.Close()
	c.DataFromReader(http.StatusOK, resource.SizeBytes, resource.ContentType, file, map[string]string{
		"Content-Disposition":     attachment(resource.Name),
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": fileCSP,
		"Cache-Control":           "private, no-cache",
	})
}

func (h *Handler) deleteResource(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := resourceIDParam(c)
	if !ok {
		return
	}
	if err := h.resources.Delete(c.Request.Context(), caller(c), brandID, id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// attachment builds a Content-Disposition header with an ASCII fallback
// name and the exact UTF-8 name in filename* (RFC 6266 and RFC 5987).
func attachment(name string) string {
	fallback := strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)
	return "attachment; filename=" + strconv.Quote(fallback) + "; filename*=UTF-8''" + encodeExtValue(name)
}

// encodeExtValue percent-encodes every byte outside the attr-char set of
// RFC 5987.
func encodeExtValue(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("!#$&+-.^_`|~", c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&0xf])
	}
	return b.String()
}

func resourceIDParam(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("resourceId"))
	if err != nil {
		fail(c, services.ErrResourceNotFound)
		return uuid.Nil, false
	}
	return id, true
}
