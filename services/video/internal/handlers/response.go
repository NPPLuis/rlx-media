package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/services"
	"github.com/in-th3-l00p/rlxmedia/services/video/internal/timeline"
)

func init() {
	// Report validation errors under the JSON field name, not the Go one.
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "" || name == "-" {
				return f.Name
			}
			return name
		})
	}
}

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func respondError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": errorBody{Code: code, Message: message}})
}

func respondInvalid(c *gin.Context, fields map[string]string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": errorBody{
		Code:    "validation_failed",
		Message: "some fields are invalid",
		Fields:  fields,
	}})
}

// fail maps a service error to its HTTP response.
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidToken):
		respondError(c, http.StatusUnauthorized, "invalid_token", err.Error())
	case errors.Is(err, services.ErrBrandNotFound):
		respondError(c, http.StatusNotFound, "brand_not_found", err.Error())
	case errors.Is(err, services.ErrProjectNotFound):
		respondError(c, http.StatusNotFound, "project_not_found", err.Error())
	case errors.Is(err, services.ErrVersionNotFound):
		respondError(c, http.StatusNotFound, "version_not_found", err.Error())
	case errors.Is(err, services.ErrForbidden):
		respondError(c, http.StatusForbidden, "forbidden", err.Error())
	case errors.Is(err, services.ErrInvalidDocument):
		var invalid *services.DocumentError
		if errors.As(err, &invalid) {
			respondInvalid(c, invalid.Fields)
			return
		}
		respondInvalid(c, map[string]string{"document": "breaks the timeline rules"})
	case errors.Is(err, services.ErrVersionConflict):
		respondError(c, http.StatusConflict, "version_conflict", err.Error())
	case errors.Is(err, services.ErrExportNotFound):
		respondError(c, http.StatusNotFound, "export_not_found", err.Error())
	case errors.Is(err, services.ErrSourceNotFound):
		respondError(c, http.StatusNotFound, "source_not_found", err.Error())
	case errors.Is(err, services.ErrExportUnfinished):
		respondError(c, http.StatusConflict, "export_in_progress", err.Error())
	case errors.Is(err, services.ErrExportNotWaiting):
		respondError(c, http.StatusConflict, "export_not_waiting", err.Error())
	case errors.Is(err, services.ErrExportNotDone):
		respondError(c, http.StatusConflict, "export_not_done", err.Error())
	case errors.Is(err, services.ErrAlreadySaved):
		respondError(c, http.StatusConflict, "already_saved", err.Error())
	case errors.Is(err, services.ErrSourceSize):
		respondInvalid(c, map[string]string{"file": "is not the size the brands service announced"})
	default:
		slog.Error("request failed", "method", c.Request.Method, "path", c.FullPath(), "error", err)
		respondError(c, http.StatusInternalServerError, "internal_error", "something went wrong")
	}
}

// bind decodes and validates the JSON body. It writes the error response and
// returns false when the body is not acceptable.
func bind(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	if err == nil {
		return true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		respondError(c, http.StatusRequestEntityTooLarge, "body_too_large", "the request body is too large")
		return false
	}
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		respondError(c, http.StatusBadRequest, "invalid_body", "the request body must be valid JSON matching the documented shape")
		return false
	}
	respondInvalid(c, fieldErrors(invalid))
	return false
}

// fieldErrors keys each problem by its JSON field name.
func fieldErrors(invalid validator.ValidationErrors) map[string]string {
	fields := make(map[string]string, len(invalid))
	for _, fe := range invalid {
		path := fe.Namespace()
		if _, rest, found := strings.Cut(path, "."); found {
			path = rest
		}
		fields[path] = fieldMessage(fe)
	}
	return fields
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "min":
		if fe.Kind() == reflect.Int {
			return "must be at least " + fe.Param()
		}
		return "must be at least " + fe.Param() + " characters"
	case "max":
		if fe.Kind() == reflect.Int {
			return "must be at most " + fe.Param()
		}
		return "must be at most " + fe.Param() + " characters"
	case "notblank":
		return "must not be blank"
	case "jsonobject":
		return "must be a JSON object, at most 2 MiB"
	case "even":
		return "must be an even number"
	case "oneof":
		return "must be one of " + strings.ReplaceAll(fe.Param(), " ", ", ")
	}
	return "is invalid"
}

// projectSummary is a project as it appears in a listing, without its
// timeline.
type projectSummary struct {
	ID        uuid.UUID `json:"id"`
	BrandID   uuid.UUID `json:"brand_id"`
	Name      string    `json:"name"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	FPS       int       `json:"fps"`
	Duration  int64     `json:"duration"`
	Version   int       `json:"version"`
	CreatedBy uuid.UUID `json:"created_by"`
	UpdatedBy uuid.UUID `json:"updated_by"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newProjectSummary(p *models.Project) projectSummary {
	return projectSummary{
		ID:        p.ID,
		BrandID:   p.BrandID,
		Name:      p.Name,
		Width:     p.Width,
		Height:    p.Height,
		FPS:       p.FPS,
		Duration:  p.Duration,
		Version:   p.Version,
		CreatedBy: p.CreatedBy,
		UpdatedBy: p.UpdatedBy,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

// projectView is one project with its timeline.
type projectView struct {
	projectSummary
	Document json.RawMessage `json:"document"`
}

func newProjectView(p *models.Project) projectView {
	document := p.Document
	if len(document) == 0 {
		document = timeline.Empty
	}
	return projectView{projectSummary: newProjectSummary(p), Document: document}
}

func listResponse[T any](c *gin.Context, data []T, p repositories.Page, total int64) {
	if data == nil {
		data = []T{}
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": gin.H{"page": p.Page, "per_page": p.PerPage, "total": total},
	})
}
