package handlers

import (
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

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/services"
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

// fail maps a service error to its HTTP response.
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrInvalidCredentials):
		respondError(c, http.StatusUnauthorized, "invalid_credentials", err.Error())
	case errors.Is(err, services.ErrInvalidToken):
		respondError(c, http.StatusUnauthorized, "invalid_token", err.Error())
	case errors.Is(err, services.ErrEmailTaken):
		respondError(c, http.StatusConflict, "email_taken", err.Error())
	case errors.Is(err, services.ErrUserNotFound):
		respondError(c, http.StatusNotFound, "user_not_found", err.Error())
	case errors.Is(err, services.ErrWrongPassword):
		respondError(c, http.StatusUnprocessableEntity, "wrong_password", err.Error())
	case errors.Is(err, services.ErrLastAdmin):
		respondError(c, http.StatusConflict, "last_admin", err.Error())
	case errors.Is(err, services.ErrCannotFollowSelf):
		respondError(c, http.StatusUnprocessableEntity, "cannot_follow_self", err.Error())
	case errors.Is(err, services.ErrFollowNotFound):
		respondError(c, http.StatusNotFound, "follow_not_found", err.Error())
	case errors.Is(err, services.ErrProfilePrivate):
		respondError(c, http.StatusForbidden, "profile_private", err.Error())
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
	fields := make(map[string]string, len(invalid))
	for _, fe := range invalid {
		fields[fe.Field()] = fieldMessage(fe)
	}
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": errorBody{
		Code:    "validation_failed",
		Message: "some fields are invalid",
		Fields:  fields,
	}})
	return false
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email address"
	case "url", "http_url":
		return "must be a valid http or https URL"
	case "min":
		return "must be at least " + fe.Param() + " characters"
	case "max":
		return "must be at most " + fe.Param() + " characters"
	case "oneof":
		return "must be one of: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "notblank":
		return "must not be blank"
	}
	return "is invalid"
}

// accountView is the full account, shown to its owner and to administrators.
type accountView struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Bio       string    `json:"bio"`
	AvatarURL string    `json:"avatar_url"`
	IsPrivate bool      `json:"is_private"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newAccountView(u *models.User) accountView {
	return accountView{
		ID:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		Bio:       u.Bio,
		AvatarURL: u.AvatarURL,
		IsPrivate: u.IsPrivate,
		Role:      u.Role,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// followStats are the follow counts of a profile and the viewer's follow of
// it. FollowStatus is omitted for visitors and for the owner.
type followStats struct {
	Followers    int64  `json:"followers_count"`
	Following    int64  `json:"following_count"`
	FollowStatus string `json:"follow_status,omitempty"`
}

// fullProfileView is the profile shown to its owner and to administrators.
type fullProfileView struct {
	accountView
	followStats
}

// profileView is what everyone else sees. A private profile shows only the
// name and picture, unless the viewer is an accepted follower; Bio and
// CreatedAt stay empty otherwise.
type profileView struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	AvatarURL string     `json:"avatar_url"`
	IsPrivate bool       `json:"is_private"`
	Bio       *string    `json:"bio,omitempty"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
	followStats
}

func newProfileView(p *services.Profile, stats followStats) profileView {
	u := p.User
	view := profileView{ID: u.ID, Name: u.Name, AvatarURL: u.AvatarURL, IsPrivate: u.IsPrivate, followStats: stats}
	if p.Details {
		view.Bio = &u.Bio
		view.CreatedAt = &u.CreatedAt
	}
	return view
}

// followView is one follow, as returned to the follower.
type followView struct {
	ID         uuid.UUID  `json:"id"`
	FollowerID uuid.UUID  `json:"follower_id"`
	FolloweeID uuid.UUID  `json:"followee_id"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
}

func newFollowView(f *models.Follow) followView {
	return followView{
		ID:         f.ID,
		FollowerID: f.FollowerID,
		FolloweeID: f.FolloweeID,
		Status:     f.Status,
		CreatedAt:  f.CreatedAt,
		AcceptedAt: f.AcceptedAt,
	}
}

// personView is one entry of a followers, following or requests list. Since
// is when the follow was accepted, or for a request when it was sent.
type personView struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatar_url"`
	IsPrivate bool      `json:"is_private"`
	Since     time.Time `json:"since"`
}

type sessionView struct {
	User             accountView `json:"user"`
	AccessToken      string      `json:"access_token"`
	AccessExpiresAt  time.Time   `json:"access_expires_at"`
	RefreshToken     string      `json:"refresh_token"`
	RefreshExpiresAt time.Time   `json:"refresh_expires_at"`
	TokenType        string      `json:"token_type"`
}

func newSessionView(s *services.Session) sessionView {
	return sessionView{
		User:             newAccountView(s.User),
		AccessToken:      s.AccessToken,
		AccessExpiresAt:  s.AccessExpiresAt,
		RefreshToken:     s.RefreshToken,
		RefreshExpiresAt: s.RefreshExpiresAt,
		TokenType:        "Bearer",
	}
}
