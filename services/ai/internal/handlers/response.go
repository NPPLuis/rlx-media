package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/services"
)

// Page sizes of the lists.
const (
	defaultPerPage = 20
	maxPerPage     = 100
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
	case errors.Is(err, services.ErrJobNotFound):
		respondError(c, http.StatusNotFound, "job_not_found", err.Error())
	case errors.Is(err, services.ErrConversationNotFound):
		respondError(c, http.StatusNotFound, "conversation_not_found", err.Error())
	case errors.Is(err, services.ErrConversationBusy):
		respondError(c, http.StatusConflict, "conversation_busy", err.Error())
	case errors.Is(err, services.ErrConversationFull):
		respondError(c, http.StatusConflict, "conversation_full", err.Error())
	case errors.Is(err, services.ErrNotWaitingForTools):
		respondError(c, http.StatusConflict, "not_waiting_for_tools", err.Error())
	case errors.Is(err, services.ErrForbidden):
		respondError(c, http.StatusForbidden, "forbidden", err.Error())
	case errors.Is(err, services.ErrNotConfigured), errors.Is(err, services.ErrAssistantNotConfigured):
		respondError(c, http.StatusServiceUnavailable, "not_configured", err.Error())
	case errors.Is(err, services.ErrJobNotDone):
		respondError(c, http.StatusConflict, "job_not_done", err.Error())
	case errors.Is(err, services.ErrJobNotWaiting):
		respondError(c, http.StatusConflict, "job_not_waiting", err.Error())
	case errors.Is(err, services.ErrAlreadySaved):
		respondError(c, http.StatusConflict, "already_saved", err.Error())
	case errors.Is(err, services.ErrInvalid):
		var invalid *services.ValidationError
		if errors.As(err, &invalid) {
			respondInvalid(c, invalid.Fields)
			return
		}
		respondInvalid(c, nil)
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
	case "max":
		if isNumber(fe.Kind()) {
			return "must be at most " + fe.Param()
		}
		if fe.Kind() == reflect.Slice {
			return "must list at most " + fe.Param()
		}
		return "must be at most " + fe.Param() + " characters"
	case "min":
		if isNumber(fe.Kind()) {
			return "must be at least " + fe.Param()
		}
		if fe.Kind() == reflect.Slice {
			return "must list at least " + fe.Param()
		}
		return "must be at least " + fe.Param() + " characters"
	case "len", "lowercase", "alpha":
		if fe.Field() == "language" {
			return "must be a two-letter ISO 639-1 code, such as en"
		}
	case "uuid":
		return "must be a UUID"
	case "oneof":
		return "must be one of " + strings.ReplaceAll(fe.Param(), " ", ", ")
	}
	return "is invalid"
}

func isNumber(k reflect.Kind) bool {
	return k >= reflect.Int && k <= reflect.Float64
}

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

func listResponse[T any](c *gin.Context, data []T, p repositories.Page, total int64) {
	if data == nil {
		data = []T{}
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": gin.H{"page": p.Page, "per_page": p.PerPage, "total": total},
	})
}
