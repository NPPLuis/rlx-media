package handlers

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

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
		Kind:  c.Query("type"),
		Sort:  c.DefaultQuery("sort", "-created_at"),
	}
	if !repositories.ValidResourceSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of name, created_at, size, optionally prefixed with - for descending")
		return
	}
	if filter.Kind != "" && !repositories.ValidKind(filter.Kind) {
		respondError(c, http.StatusBadRequest, "invalid_query", "type must be one of "+strings.Join(repositories.Kinds, ", "))
		return
	}
	if filter.Folder, ok = folderScopeQuery(c, "folder"); !ok {
		return
	}
	if raw := c.Query("tag"); raw != "" {
		if filter.Tag, ok = services.NormalizeTag(raw); !ok {
			respondError(c, http.StatusBadRequest, "invalid_query", "tag is not a valid tag")
			return
		}
	}
	if raw := c.Query("author"); raw != "" {
		author, err := uuid.Parse(raw)
		if err != nil {
			respondError(c, http.StatusBadRequest, "invalid_query", "author must be an account ID")
			return
		}
		filter.Uploader = &author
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
	var folder *uuid.UUID
	if raw := c.Query("folder_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			fail(c, services.ErrFolderNotFound)
			return
		}
		folder = &id
	}
	content, filename, ok := h.filePart(c, h.maxUploadBytes)
	if !ok {
		return
	}
	resource, err := h.resources.Upload(c.Request.Context(), caller(c), brandID, folder, filename, content)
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
	serveFile(c, file, resource.ContentType, resource.CreatedAt, map[string]string{
		"Content-Disposition":     attachment(resource.Name),
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": fileCSP,
		"Cache-Control":           "private, no-cache",
	})
}

// serveFile answers with a stored file and honours Range requests, so the
// video editor can play a long clip and seek in it without downloading all of
// it first. The content never changes after upload, so the upload time serves
// as its modification time for conditional requests.
func serveFile(c *gin.Context, content io.ReadSeeker, contentType string, modified time.Time, headers map[string]string) {
	header := c.Writer.Header()
	for name, value := range headers {
		header.Set(name, value)
	}
	// Set beforehand so ServeContent neither sniffs nor guesses from a name.
	header.Set("Content-Type", contentType)
	http.ServeContent(c.Writer, c.Request, "", modified, content)
}

func (h *Handler) getThumbnail(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := resourceIDParam(c)
	if !ok {
		return
	}
	file, err := h.resources.OpenThumbnail(c.Request.Context(), caller(c), brandID, id)
	if err != nil {
		fail(c, err)
		return
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		fail(c, err)
		return
	}
	// A file's thumbnail never changes, so it may be kept for a day.
	c.DataFromReader(http.StatusOK, stat.Size(), "image/jpeg", file, map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": fileCSP,
		"Cache-Control":           "private, max-age=86400",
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

type updateResourceRequest struct {
	Name     *string    `json:"name" binding:"omitnil,filename"`
	FolderID nullableID `json:"folder_id"`
}

func (h *Handler) updateResource(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := resourceIDParam(c)
	if !ok {
		return
	}
	var req updateResourceRequest
	if !bind(c, &req) {
		return
	}
	if req.FolderID.Invalid {
		respondInvalid(c, map[string]string{"folder_id": "must be a folder ID or null"})
		return
	}
	resource, err := h.resources.Update(c.Request.Context(), caller(c), brandID, id, services.ResourceUpdate{
		Name:   req.Name,
		Folder: req.FolderID.update(),
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newResourceView(resource))
}

type addTagRequest struct {
	Name string `json:"name" binding:"required,tag"`
}

func (h *Handler) addTag(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := resourceIDParam(c)
	if !ok {
		return
	}
	var req addTagRequest
	if !bind(c, &req) {
		return
	}
	resource, err := h.resources.AddTag(c.Request.Context(), caller(c), brandID, id, req.Name)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newResourceView(resource))
}

func (h *Handler) removeTag(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := resourceIDParam(c)
	if !ok {
		return
	}
	resource, err := h.resources.RemoveTag(c.Request.Context(), caller(c), brandID, id, c.Param("tag"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newResourceView(resource))
}

func (h *Handler) listTags(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	filter := repositories.TagFilter{
		Query: strings.ToLower(strings.Join(strings.Fields(c.Query("q")), " ")),
		Sort:  c.DefaultQuery("sort", "name"),
	}
	if !repositories.ValidTagSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of name, count, optionally prefixed with - for descending")
		return
	}
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	rows, total, err := h.resources.Tags(c.Request.Context(), caller(c), brandID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]tagView, len(rows))
	for i, r := range rows {
		data[i] = tagView{Name: r.Tag, Count: r.Count}
	}
	listResponse(c, data, filter.Page, total)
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
