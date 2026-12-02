package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/services"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
	// maxDocumentBytes caps a template document, the same as a design's.
	maxDocumentBytes = 2 << 20
)

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
			return strings.TrimSpace(fl.Field().String()) != ""
		})
		v.RegisterValidation("jsonobject", func(fl validator.FieldLevel) bool {
			return validDocument(fl.Field().Bytes())
		})
		v.RegisterValidation("tag", func(fl validator.FieldLevel) bool {
			_, ok := services.NormalizeTag(fl.Field().String())
			return ok
		})
		v.RegisterStructValidation(func(sl validator.StructLevel) {
			req := sl.Current().Interface().(updateTemplateRequest)
			set := 0
			for _, isSet := range []bool{req.Width != nil, req.Height != nil, req.Document != nil} {
				if isSet {
					set++
				}
			}
			if set != 0 && set != 3 {
				sl.ReportError(req.Document, "document", "Document", "with_content", "")
			}
		}, updateTemplateRequest{})
	}
}

// validDocument accepts a JSON object of at most maxDocumentBytes. What is
// inside is the editor's business; the service stores it as sent.
func validDocument(raw []byte) bool {
	if len(raw) > maxDocumentBytes || !json.Valid(raw) {
		return false
	}
	return bytes.HasPrefix(bytes.TrimLeft(raw, " \t\r\n"), []byte("{"))
}

// The oneof lists must match models.Categories and the types.
type publishTemplateRequest struct {
	DesignID    string          `json:"design_id" binding:"required,uuid"`
	Title       string          `json:"title" binding:"required,notblank,max=100"`
	Description string          `json:"description" binding:"max=1000"`
	Category    string          `json:"category" binding:"required,oneof=post story banner presentation print other"`
	Tags        []string        `json:"tags" binding:"max=10,dive,tag"`
	Width       int             `json:"width" binding:"required,min=1,max=10000"`
	Height      int             `json:"height" binding:"required,min=1,max=10000"`
	Document    json.RawMessage `json:"document" binding:"required,jsonobject"`
}

type updateTemplateRequest struct {
	Title       *string          `json:"title" binding:"omitnil,notblank,max=100"`
	Description *string          `json:"description" binding:"omitnil,max=1000"`
	Category    *string          `json:"category" binding:"omitnil,oneof=post story banner presentation print other"`
	Tags        *[]string        `json:"tags" binding:"omitnil,max=10,dive,tag"`
	Width       *int             `json:"width" binding:"omitnil,min=1,max=10000"`
	Height      *int             `json:"height" binding:"omitnil,min=1,max=10000"`
	Document    *json.RawMessage `json:"document" binding:"omitnil,jsonobject"`
}

func (h *Handler) listTemplates(c *gin.Context) {
	filter, ok := templateFilter(c)
	if !ok {
		return
	}
	views, total, err := h.templates.List(c.Request.Context(), caller(c), filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]templateSummary, len(views))
	for i := range views {
		data[i] = newTemplateSummary(&views[i])
	}
	listResponse(c, data, filter.Page, total)
}

// templateFilter reads the listing query. Every value is checked against a
// fixed set or parsed, so nothing from the query reaches SQL unchecked.
func templateFilter(c *gin.Context) (repositories.TemplateFilter, bool) {
	f := repositories.TemplateFilter{
		Query: strings.TrimSpace(c.Query("q")),
		Sort:  c.DefaultQuery("sort", "-published_at"),
	}
	if len([]rune(f.Query)) > 100 {
		return f, invalidQuery(c, "q must be at most 100 characters")
	}
	if !repositories.ValidTemplateSort(f.Sort) {
		return f, invalidQuery(c, "sort must be one of published_at, title, likes, copies, optionally prefixed with - for descending")
	}
	if f.Type = c.Query("type"); f.Type != "" && f.Type != models.TypeDesign {
		return f, invalidQuery(c, "type must be design")
	}
	if f.Category = c.Query("category"); f.Category != "" && !slices.Contains(models.Categories, f.Category) {
		return f, invalidQuery(c, "category must be one of "+strings.Join(models.Categories, ", "))
	}
	var ok bool
	if f.BrandID, ok = uuidQuery(c, "brand"); !ok {
		return f, false
	}
	if f.AuthorID, ok = uuidQuery(c, "author"); !ok {
		return f, false
	}
	if raw := c.Query("tag"); raw != "" {
		if f.Tag, ok = services.NormalizeTag(raw); !ok {
			return f, invalidQuery(c, "tag is not a valid tag")
		}
	}
	if f.Page, ok = pageQuery(c); !ok {
		return f, false
	}
	return f, true
}

func (h *Handler) getTemplate(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrTemplateNotFound)
	if !ok {
		return
	}
	view, err := h.templates.Get(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newTemplateDetail(view))
}

func (h *Handler) designTemplate(c *gin.Context) {
	id, ok := uuidParam(c, "designId", services.ErrDesignNotFound)
	if !ok {
		return
	}
	view, err := h.templates.PublishedFrom(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newTemplateSummary(view))
}

func (h *Handler) publishTemplate(c *gin.Context) {
	var req publishTemplateRequest
	if !bind(c, &req) {
		return
	}
	view, err := h.templates.Publish(c.Request.Context(), caller(c), services.PublishInput{
		DesignID:    uuid.MustParse(req.DesignID),
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		Tags:        req.Tags,
		Width:       req.Width,
		Height:      req.Height,
		Document:    req.Document,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newTemplateDetail(view))
}

func (h *Handler) updateTemplate(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrTemplateNotFound)
	if !ok {
		return
	}
	var req updateTemplateRequest
	if !bind(c, &req) {
		return
	}
	view, err := h.templates.Update(c.Request.Context(), caller(c), id, services.TemplateUpdate{
		Title:       req.Title,
		Description: req.Description,
		Category:    req.Category,
		Tags:        req.Tags,
		Width:       req.Width,
		Height:      req.Height,
		Document:    req.Document,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newTemplateDetail(view))
}

func (h *Handler) deleteTemplate(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrTemplateNotFound)
	if !ok {
		return
	}
	if err := h.templates.Delete(c.Request.Context(), caller(c), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) likeTemplate(c *gin.Context)   { h.setLike(c, true) }
func (h *Handler) unlikeTemplate(c *gin.Context) { h.setLike(c, false) }

func (h *Handler) setLike(c *gin.Context, like bool) {
	id, ok := uuidParam(c, "id", services.ErrTemplateNotFound)
	if !ok {
		return
	}
	set := h.templates.Unlike
	if like {
		set = h.templates.Like
	}
	state, err := set(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"liked": state.Liked, "likes_count": state.LikesCount})
}

func (h *Handler) listCategories(c *gin.Context) {
	categories, err := h.templates.Categories(c.Request.Context())
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]gin.H, len(categories))
	for i, cat := range categories {
		data[i] = gin.H{"name": cat.Name, "count": cat.Count}
	}
	listResponse(c, data, repositories.Page{Page: 1, PerPage: len(data)}, int64(len(data)))
}

func (h *Handler) listTags(c *gin.Context) {
	f := repositories.TagFilter{Sort: c.DefaultQuery("sort", "-count")}
	if !repositories.ValidTagSort(f.Sort) {
		invalidQuery(c, "sort must be one of name, count, optionally prefixed with - for descending")
		return
	}
	if raw := strings.TrimSpace(c.Query("q")); raw != "" {
		var ok bool
		if f.Prefix, ok = services.NormalizeTag(raw); !ok {
			invalidQuery(c, "q is not the start of a valid tag")
			return
		}
	}
	var ok bool
	if f.Page, ok = pageQuery(c); !ok {
		return
	}
	tags, total, err := h.templates.Tags(c.Request.Context(), f)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]gin.H, len(tags))
	for i, t := range tags {
		data[i] = gin.H{"name": t.Tag, "count": t.Count}
	}
	listResponse(c, data, f.Page, total)
}

// templateSummary is a template as it appears in a listing, without its
// document.
type templateSummary struct {
	ID          uuid.UUID  `json:"id"`
	Type        string     `json:"type"`
	Category    string     `json:"category"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Tags        []string   `json:"tags"`
	Width       int        `json:"width"`
	Height      int        `json:"height"`
	LikesCount  int        `json:"likes_count"`
	CopiesCount int        `json:"copies_count"`
	Brand       brandView  `json:"brand"`
	Author      authorView `json:"author"`
	Liked       bool       `json:"liked"`
	CanEdit     bool       `json:"can_edit"`
	DesignID    *uuid.UUID `json:"design_id,omitempty"`
	PublishedAt time.Time  `json:"published_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type brandView struct {
	ID     uuid.UUID     `json:"id"`
	Name   string        `json:"name"`
	Colors models.Colors `json:"colors"`
}

type authorView struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
}

func newTemplateSummary(v *services.TemplateView) templateSummary {
	s := templateSummary{
		ID:          v.ID,
		Type:        v.Type,
		Category:    v.Category,
		Title:       v.Title,
		Description: v.Description,
		Tags:        v.Tags,
		Width:       v.Width,
		Height:      v.Height,
		LikesCount:  v.LikesCount,
		CopiesCount: v.CopiesCount,
		Brand:       brandView{ID: v.BrandID, Colors: models.Colors{}},
		Author:      authorView{ID: v.AuthorID},
		Liked:       v.Liked,
		CanEdit:     v.CanEdit,
		PublishedAt: v.PublishedAt,
		UpdatedAt:   v.UpdatedAt,
	}
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if v.Brand != nil {
		s.Brand.Name = v.Brand.Name
		if v.Brand.Colors != nil {
			s.Brand.Colors = v.Brand.Colors
		}
	}
	if v.Author != nil {
		s.Author.Name, s.Author.AvatarURL = v.Author.Name, v.Author.AvatarURL
	}
	// The source design is only of use to those who may open it.
	if v.CanEdit {
		s.DesignID = v.DesignID
	}
	return s
}

// templateDetail is one template with its document.
type templateDetail struct {
	templateSummary
	Document json.RawMessage `json:"document"`
}

func newTemplateDetail(v *services.TemplateView) templateDetail {
	document := v.Document
	if len(document) == 0 {
		document = json.RawMessage("{}")
	}
	return templateDetail{templateSummary: newTemplateSummary(v), Document: document}
}

// uuidParam reads a path ID. A malformed one cannot name anything, so it is
// reported as notFound.
func uuidParam(c *gin.Context, name string, notFound error) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		fail(c, notFound)
		return uuid.Nil, false
	}
	return id, true
}

// uuidQuery reads an optional ID from the query.
func uuidQuery(c *gin.Context, key string) (uuid.UUID, bool) {
	raw := c.Query(key)
	if raw == "" {
		return uuid.Nil, true
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, invalidQuery(c, key+" must be an ID")
	}
	return id, true
}

func invalidQuery(c *gin.Context, message string) bool {
	respondError(c, http.StatusBadRequest, "invalid_query", message)
	return false
}

// pageQuery reads page and per_page.
func pageQuery(c *gin.Context) (repositories.Page, bool) {
	p := repositories.Page{Page: 1, PerPage: defaultPerPage}
	var ok bool
	if p.Page, ok = positiveQuery(c, "page", p.Page, 1<<20); !ok {
		return p, false
	}
	if p.PerPage, ok = positiveQuery(c, "per_page", p.PerPage, maxPerPage); !ok {
		return p, false
	}
	return p, true
}

func positiveQuery(c *gin.Context, key string, fallback, max int) (int, bool) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > max {
		return 0, invalidQuery(c, key+" must be a whole number between 1 and "+strconv.Itoa(max))
	}
	return n, true
}
