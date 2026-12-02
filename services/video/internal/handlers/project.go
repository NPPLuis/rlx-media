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

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/services"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
	// maxDocumentBytes caps a timeline document.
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
		// H.264 encodes frames whose sides are even.
		v.RegisterValidation("even", func(fl validator.FieldLevel) bool {
			return fl.Field().Int()%2 == 0
		})
	}
}

// validDocument accepts a JSON object of at most maxDocumentBytes. The
// timeline rules themselves are applied by the project service.
func validDocument(raw []byte) bool {
	if len(raw) > maxDocumentBytes || !json.Valid(raw) {
		return false
	}
	return bytes.HasPrefix(bytes.TrimLeft(raw, " \t\r\n"), []byte("{"))
}

type createProjectRequest struct {
	Name     string          `json:"name" binding:"required,notblank,max=100"`
	Width    int             `json:"width" binding:"required,min=16,max=4096,even"`
	Height   int             `json:"height" binding:"required,min=16,max=4096,even"`
	FPS      int             `json:"fps" binding:"omitempty,oneof=24 25 30 50 60"`
	Document json.RawMessage `json:"document" binding:"omitempty,jsonobject"`
}

type updateProjectRequest struct {
	Version  int              `json:"version" binding:"required,min=1"`
	Name     *string          `json:"name" binding:"omitnil,notblank,max=100"`
	Width    *int             `json:"width" binding:"omitnil,min=16,max=4096,even"`
	Height   *int             `json:"height" binding:"omitnil,min=16,max=4096,even"`
	FPS      *int             `json:"fps" binding:"omitnil,oneof=24 25 30 50 60"`
	Document *json.RawMessage `json:"document" binding:"omitnil,jsonobject"`
}

func (h *Handler) listProjects(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	filter := repositories.ProjectFilter{
		Query: strings.TrimSpace(c.Query("q")),
		Sort:  c.DefaultQuery("sort", "-updated_at"),
	}
	if !repositories.ValidProjectSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of name, created_at, updated_at, duration, optionally prefixed with - for descending")
		return
	}
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	projects, total, err := h.projects.List(c.Request.Context(), caller(c), brandID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]projectSummary, len(projects))
	for i := range projects {
		data[i] = newProjectSummary(&projects[i])
	}
	listResponse(c, data, filter.Page, total)
}

func (h *Handler) createProject(c *gin.Context) {
	brandID, ok := uuidParam(c, "brandId", services.ErrBrandNotFound)
	if !ok {
		return
	}
	var req createProjectRequest
	if !bind(c, &req) {
		return
	}
	project, err := h.projects.Create(c.Request.Context(), caller(c), brandID, services.ProjectInput{
		Name:     req.Name,
		Width:    req.Width,
		Height:   req.Height,
		FPS:      req.FPS,
		Document: req.Document,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newProjectView(project))
}

func (h *Handler) getProject(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrProjectNotFound)
	if !ok {
		return
	}
	project, err := h.projects.Get(c.Request.Context(), caller(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newProjectView(project))
}

func (h *Handler) updateProject(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrProjectNotFound)
	if !ok {
		return
	}
	var req updateProjectRequest
	if !bind(c, &req) {
		return
	}
	project, err := h.projects.Update(c.Request.Context(), caller(c), id, services.ProjectUpdate{
		Version:  req.Version,
		Name:     req.Name,
		Width:    req.Width,
		Height:   req.Height,
		FPS:      req.FPS,
		Document: req.Document,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newProjectView(project))
}

func (h *Handler) deleteProject(c *gin.Context) {
	id, ok := uuidParam(c, "id", services.ErrProjectNotFound)
	if !ok {
		return
	}
	if err := h.projects.Delete(c.Request.Context(), caller(c), id); err != nil {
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
