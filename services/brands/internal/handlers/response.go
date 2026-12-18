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
	case errors.Is(err, services.ErrUnreadableMedia):
		respondInvalid(c, map[string]string{"file": "must be a video or audio file that can be played"})
	case errors.Is(err, services.ErrThumbnailNotFound):
		respondError(c, http.StatusNotFound, "thumbnail_not_found", err.Error())
	case errors.Is(err, services.ErrFolderNotFound):
		respondError(c, http.StatusNotFound, "folder_not_found", err.Error())
	case errors.Is(err, services.ErrFolderExists):
		respondError(c, http.StatusConflict, "folder_exists", err.Error())
	case errors.Is(err, services.ErrFolderCycle):
		respondError(c, http.StatusConflict, "folder_cycle", err.Error())
	case errors.Is(err, services.ErrFolderNotEmpty):
		respondError(c, http.StatusConflict, "folder_not_empty", err.Error())
	case errors.Is(err, services.ErrTagNotFound):
		respondError(c, http.StatusNotFound, "tag_not_found", err.Error())
	case errors.Is(err, services.ErrTooManyTags):
		respondError(c, http.StatusConflict, "too_many_tags", err.Error())
	case errors.Is(err, services.ErrInvalidName):
		respondInvalid(c, map[string]string{"name": fieldMessages["filename"]})
	case errors.Is(err, services.ErrInvalidTag):
		respondInvalid(c, map[string]string{"name": fieldMessages["tag"]})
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
	if msg, ok := fieldMessages[fe.Tag()]; ok {
		return msg
	}
	return "is invalid"
}

// fieldMessages explain the rules of the library's own validators.
var fieldMessages = map[string]string{
	"foldername": "must be 1 to 100 characters without slashes or control characters",
	"filename":   "must be 1 to 255 bytes without slashes or control characters",
	"tag":        "must be 1 to 40 letters, digits, spaces, hyphens or underscores, starting with a letter or digit",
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

// fontView is one file of a brand font, with what the editors need to load it.
type fontView struct {
	Name        string    `json:"name"`
	Weight      int       `json:"weight"`
	ResourceID  uuid.UUID `json:"resource_id"`
	FileName    string    `json:"file_name"`
	ContentType string    `json:"content_type"`
}

// brandView is one brand with everything its members see.
type brandView struct {
	brandSummary
	Fonts        []fontView      `json:"fonts"`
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
		Fonts:        make([]fontView, 0, len(d.Fonts)),
	}
	for _, f := range d.Fonts {
		file := d.FontFiles[f.ResourceID]
		view.Fonts = append(view.Fonts, fontView{Name: f.Name, Weight: f.Weight, ResourceID: f.ResourceID, FileName: file.Name, ContentType: file.ContentType})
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
	Kind        string       `json:"kind"`
	SizeBytes   int64        `json:"size_bytes"`
	FolderID    *uuid.UUID   `json:"folder_id"`
	Tags        []string     `json:"tags"`
	UploadedBy  uploaderView `json:"uploaded_by"`
	CreatedAt   time.Time    `json:"created_at"`
	// What FFprobe found; null when the file was not probed or the value
	// does not apply.
	DurationMS   *int64 `json:"duration_ms"`
	Width        *int   `json:"width"`
	Height       *int   `json:"height"`
	HasVideo     *bool  `json:"has_video"`
	HasAudio     *bool  `json:"has_audio"`
	HasThumbnail bool   `json:"has_thumbnail"`
}

func newResourceView(r *repositories.ResourceRow) resourceView {
	tags := r.Tags
	if tags == nil {
		tags = []string{}
	}
	return resourceView{
		ID:           r.ID,
		Name:         r.Name,
		ContentType:  r.ContentType,
		Kind:         repositories.ResourceKind(r.ContentType),
		SizeBytes:    r.SizeBytes,
		FolderID:     r.FolderID,
		Tags:         tags,
		UploadedBy:   uploaderView{ID: r.UploadedBy, Name: r.UploaderName},
		CreatedAt:    r.CreatedAt,
		DurationMS:   r.DurationMS,
		Width:        r.Width,
		Height:       r.Height,
		HasVideo:     r.HasVideo,
		HasAudio:     r.HasAudio,
		HasThumbnail: r.ThumbnailKey != nil,
	}
}

type tagView struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type folderView struct {
	ID            uuid.UUID  `json:"id"`
	Name          string     `json:"name"`
	ParentID      *uuid.UUID `json:"parent_id"`
	FolderCount   int64      `json:"folder_count"`
	ResourceCount int64      `json:"resource_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func newFolderView(r *repositories.FolderRow) folderView {
	return folderView{
		ID:            r.ID,
		Name:          r.Name,
		ParentID:      r.ParentID,
		FolderCount:   r.FolderCount,
		ResourceCount: r.ResourceCount,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

type pathEntry struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// folderDetailView adds the path from the top of the library, outermost
// first and ending with the folder itself, for breadcrumbs.
type folderDetailView struct {
	folderView
	Path []pathEntry `json:"path"`
}

func newFolderDetailView(d *services.FolderDetail) folderDetailView {
	path := make([]pathEntry, len(d.Path))
	for i, f := range d.Path {
		path[i] = pathEntry{ID: f.ID, Name: f.Name}
	}
	return folderDetailView{folderView: newFolderView(&d.FolderRow), Path: path}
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
