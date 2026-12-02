package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/services"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
	// maxDocumentBytes caps a design document.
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

type createDesignRequest struct {
	Name     string          `json:"name" binding:"required,notblank,max=100"`
	Width    int             `json:"width" binding:"required,min=1,max=10000"`
	Height   int             `json:"height" binding:"required,min=1,max=10000"`
	Document json.RawMessage `json:"document" binding:"omitempty,jsonobject"`
	// TemplateID names the gallery template the design is copied from.
	TemplateID *uuid.UUID `json:"template_id"`
}

type updateDesignRequest struct {
	Version  int              `json:"version" binding:"required,min=1"`
	Name     *string          `json:"name" binding:"omitnil,notblank,max=100"`
	Width    *int             `json:"width" binding:"omitnil,min=1,max=10000"`
	Height   *int             `json:"height" binding:"omitnil,min=1,max=10000"`
	Document *json.RawMessage `json:"document" binding:"omitnil,jsonobject"`
}

func (h *Handler) listDesigns(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	filter := repositories.DesignFilter{
		Query: strings.TrimSpace(c.Query("q")),
		Sort:  c.DefaultQuery("sort", "-updated_at"),
	}
	if !repositories.ValidDesignSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of name, created_at, updated_at, optionally prefixed with - for descending")
		return
	}
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	designs, total, err := h.designs.List(c.Request.Context(), caller(c), brandID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]designSummary, len(designs))
	for i := range designs {
		data[i] = newDesignSummary(&designs[i])
	}
	listResponse(c, data, filter.Page, total)
}

func (h *Handler) createDesign(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	var req createDesignRequest
	if !bind(c, &req) {
		return
	}
	design, err := h.designs.Create(c.Request.Context(), caller(c), brandID, services.DesignInput{
		Name:       req.Name,
		Width:      req.Width,
		Height:     req.Height,
		Document:   req.Document,
		TemplateID: req.TemplateID,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newDesignView(design))
}

func (h *Handler) getDesign(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrDesignNotFound)
	if !ok {
		return
	}
	design, err := h.designs.Get(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newDesignView(design))
}

func (h *Handler) updateDesign(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrDesignNotFound)
	if !ok {
		return
	}
	var req updateDesignRequest
	if !bind(c, &req) {
		return
	}
	design, err := h.designs.Update(c.Request.Context(), caller(c), id, services.DesignUpdate{
		Version:  req.Version,
		Name:     req.Name,
		Width:    req.Width,
		Height:   req.Height,
		Document: req.Document,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newDesignView(design))
}

func (h *Handler) deleteDesign(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrDesignNotFound)
	if !ok {
		return
	}
	if err := h.designs.Delete(c.Request.Context(), caller(c), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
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
		respondError(c, http.StatusBadRequest, "invalid_query", key+" must be a whole number between 1 and "+strconv.Itoa(max))
		return 0, false
	}
	return n, true
}
