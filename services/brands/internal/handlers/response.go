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

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/services"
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
	case errors.Is(err, services.ErrForbidden):
		respondError(c, http.StatusForbidden, "forbidden", err.Error())
	case errors.Is(err, services.ErrResourceNotFound):
		respondError(c, http.StatusNotFound, "resource_not_found", err.Error())
	case errors.Is(err, services.ErrLogoNotFound):
		respondError(c, http.StatusNotFound, "logo_not_found", err.Error())
	case errors.Is(err, services.ErrCollaboratorNotFound):
		respondError(c, http.StatusNotFound, "collaborator_not_found", err.Error())
	case errors.Is(err, services.ErrUserNotFound):
		respondError(c, http.StatusNotFound, "user_not_found", err.Error())
	case errors.Is(err, services.ErrAlreadyCollaborator):
		respondError(c, http.StatusConflict, "already_collaborator", err.Error())
	case errors.Is(err, services.ErrOwnerImmutable):
		respondError(c, http.StatusConflict, "owner_immutable", err.Error())
	case errors.Is(err, services.ErrFileTooLarge):
		respondError(c, http.StatusRequestEntityTooLarge, "file_too_large", err.Error())
	case errors.Is(err, services.ErrUnsupportedFile):
		respondError(c, http.StatusUnsupportedMediaType, "unsupported_file", "the logo must be a PNG, JPEG, WebP or SVG image")
	case errors.Is(err, services.ErrEmptyFile):
		respondInvalid(c, map[string]string{"file": "must not be empty"})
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
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		respondError(c, http.StatusBadRequest, "invalid_body", "the request body must be valid JSON matching the documented shape")
		return false
	}
	respondInvalid(c, fieldErrors(invalid))
	return false
}

// fieldErrors keys each problem by its JSON path, such as colors[2].hex.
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
	case "email":
		return "must be a valid email address"
	case "min":
		return "must be at least " + fe.Param() + " characters"
	case "max":
		if fe.Kind() == reflect.Slice {
			return "must have at most " + fe.Param() + " items"
		}
		return "must be at most " + fe.Param() + " characters"
	case "oneof":
		return "must be one of: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "notblank":
		return "must not be blank"
	case "hexcolor6":
		return "must be a hex color such as #1a2b3c"
	case "jsonarray":
		return "must be a JSON array of blocks, at most 512 KiB"
	}
	return "is invalid"
}

// brandSummary is a brand as it appears in a listing.
type brandSummary struct {
	ID                uuid.UUID     `json:"id"`
	Name              string        `json:"name"`
	ShortDescription  string        `json:"short_description"`
	HasLogo           bool          `json:"has_logo"`
	Role              string        `json:"role"`
	Colors            models.Colors `json:"colors"`
	ResourceCount     int64         `json:"resource_count"`
	CollaboratorCount int64         `json:"collaborator_count"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

func newBrandSummary(r *repositories.BrandRow) brandSummary {
	colors := r.Colors
	if colors == nil {
		colors = models.Colors{}
	}
	return brandSummary{
		ID:                r.ID,
		Name:              r.Name,
		ShortDescription:  r.ShortDescription,
		HasLogo:           r.LogoKey != nil,
		Role:              r.Role,
		Colors:            colors,
		ResourceCount:     r.ResourceCount,
		CollaboratorCount: r.CollaboratorCount,
		CreatedAt:         r.CreatedAt,
		UpdatedAt:         r.UpdatedAt,
	}
}

type ownerView struct {
	ID    uuid.UUID `json:"id"`
	Name  string    `json:"name"`
	Email string    `json:"email"`
}

// brandView is one brand with everything its members see.
type brandView struct {
	brandSummary
	Description  json.RawMessage `json:"description"`
	StorageBytes int64           `json:"storage_bytes"`
	Owner        ownerView       `json:"owner"`
}

func newBrandView(d *services.BrandDetail) brandView {
	description := d.Description
	if len(description) == 0 {
		description = json.RawMessage("[]")
	}
	view := brandView{
		brandSummary: newBrandSummary(&d.BrandRow),
		Description:  description,
		StorageBytes: d.StorageBytes,
		Owner:        ownerView{ID: d.OwnerID},
	}
	if d.Owner != nil {
		view.Owner.Name = d.Owner.Name
		view.Owner.Email = d.Owner.Email
	}
	return view
}

type uploaderView struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type resourceView struct {
	ID          uuid.UUID    `json:"id"`
	Name        string       `json:"name"`
	ContentType string       `json:"content_type"`
	SizeBytes   int64        `json:"size_bytes"`
	UploadedBy  uploaderView `json:"uploaded_by"`
	CreatedAt   time.Time    `json:"created_at"`
}

func newResourceView(r *repositories.ResourceRow) resourceView {
	return resourceView{
		ID:          r.ID,
		Name:        r.Name,
		ContentType: r.ContentType,
		SizeBytes:   r.SizeBytes,
		UploadedBy:  uploaderView{ID: r.UploadedBy, Name: r.UploaderName},
		CreatedAt:   r.CreatedAt,
	}
}

type memberUserView struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	AvatarURL string    `json:"avatar_url"`
}

type collaboratorView struct {
	User    memberUserView `json:"user"`
	Role    string         `json:"role"`
	AddedAt time.Time      `json:"added_at"`
}

func newCollaboratorView(r *repositories.CollaboratorRow) collaboratorView {
	return collaboratorView{
		User:    memberUserView{ID: r.UserID, Name: r.Name, Email: r.Email, AvatarURL: r.AvatarURL},
		Role:    r.Role,
		AddedAt: r.CreatedAt,
	}
}

type statsView struct {
	Brands        int64 `json:"brands"`
	Resources     int64 `json:"resources"`
	StorageBytes  int64 `json:"storage_bytes"`
	Collaborators int64 `json:"collaborators"`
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
