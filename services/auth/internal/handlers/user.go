package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/services"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
)

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
			return strings.TrimSpace(fl.Field().String()) != ""
		})
	}
}

type updateProfileRequest struct {
	Name      *string `json:"name" binding:"omitnil,notblank,max=100"`
	Bio       *string `json:"bio" binding:"omitnil,max=500"`
	AvatarURL *string `json:"avatar_url" binding:"omitnil,omitempty,http_url,max=2048"`
	IsPrivate *bool   `json:"is_private"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72"`
}

type setRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=member admin"`
}

func (h *Handler) getMe(c *gin.Context) {
	user, err := h.users.Get(c.Request.Context(), currentClaims(c).UserID())
	if err != nil {
		fail(c, accountGone(err))
		return
	}
	c.JSON(http.StatusOK, newAccountView(user))
}

func (h *Handler) updateMe(c *gin.Context) {
	var req updateProfileRequest
	if !bind(c, &req) {
		return
	}
	user, err := h.users.UpdateProfile(c.Request.Context(), currentClaims(c).UserID(), services.ProfileUpdate{
		Name:      req.Name,
		Bio:       req.Bio,
		AvatarURL: req.AvatarURL,
		IsPrivate: req.IsPrivate,
	})
	if err != nil {
		fail(c, accountGone(err))
		return
	}
	c.JSON(http.StatusOK, newAccountView(user))
}

func (h *Handler) changeMyPassword(c *gin.Context) {
	var req changePasswordRequest
	if !bind(c, &req) {
		return
	}
	err := h.users.ChangePassword(c.Request.Context(), currentClaims(c).UserID(), req.CurrentPassword, req.NewPassword)
	if err != nil {
		fail(c, accountGone(err))
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) deleteMe(c *gin.Context) {
	if err := h.users.Delete(c.Request.Context(), currentClaims(c).UserID()); err != nil {
		fail(c, accountGone(err))
		return
	}
	c.Status(http.StatusNoContent)
}

// getProfile shows a profile to anyone. The owner and administrators get the
// full account; everyone else gets the view their follow allows.
func (h *Handler) getProfile(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	p, err := h.follows.Profile(c.Request.Context(), currentViewer(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	stats := followStats{Followers: p.Followers, Following: p.Following, FollowStatus: p.FollowStatus}
	if p.Full {
		c.JSON(http.StatusOK, fullProfileView{accountView: newAccountView(p.User), followStats: stats})
		return
	}
	c.JSON(http.StatusOK, newProfileView(p, stats))
}

func (h *Handler) listUsers(c *gin.Context) {
	filter := repositories.UserFilter{
		Query:   strings.TrimSpace(c.Query("q")),
		Role:    c.Query("role"),
		Sort:    c.DefaultQuery("sort", "-created_at"),
		Page:    1,
		PerPage: defaultPerPage,
	}
	if filter.Role != "" && filter.Role != models.RoleMember && filter.Role != models.RoleAdmin {
		respondError(c, http.StatusBadRequest, "invalid_query", "role must be member or admin")
		return
	}
	if !repositories.ValidUserSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of created_at, name, email, optionally prefixed with - for descending")
		return
	}
	var ok bool
	if filter.Page, ok = positiveQuery(c, "page", filter.Page, 1<<20); !ok {
		return
	}
	if filter.PerPage, ok = positiveQuery(c, "per_page", filter.PerPage, maxPerPage); !ok {
		return
	}

	users, total, err := h.users.List(c.Request.Context(), filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]accountView, len(users))
	for i := range users {
		data[i] = newAccountView(&users[i])
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": gin.H{"page": filter.Page, "per_page": filter.PerPage, "total": total},
	})
}

func (h *Handler) adminGetUser(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	user, err := h.users.Get(c.Request.Context(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newAccountView(user))
}

func (h *Handler) setUserRole(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	var req setRoleRequest
	if !bind(c, &req) {
		return
	}
	user, err := h.users.SetRole(c.Request.Context(), id, req.Role)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newAccountView(user))
}

func (h *Handler) adminDeleteUser(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	if err := h.users.Delete(c.Request.Context(), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// accountGone turns "user not found" into an invalid token for the /users/me
// routes: the token is well formed but its account was deleted.
func accountGone(err error) error {
	if errors.Is(err, services.ErrUserNotFound) {
		return services.ErrInvalidToken
	}
	return err
}

func userIDParam(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusNotFound, "user_not_found", services.ErrUserNotFound.Error())
		return uuid.Nil, false
	}
	return id, true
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
