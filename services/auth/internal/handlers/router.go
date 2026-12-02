// Package handlers is the HTTP layer: it decodes requests, calls the
// services and encodes the responses.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/services"
)

type Handler struct {
	auth    *services.AuthService
	users   *services.UserService
	follows *services.FollowService
	tokens  *services.TokenService
}

func New(auth *services.AuthService, users *services.UserService, follows *services.FollowService, tokens *services.TokenService) *Handler {
	return &Handler{auth: auth, users: users, follows: follows, tokens: tokens}
}

func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.NoRoute(func(c *gin.Context) {
		respondError(c, http.StatusNotFound, "not_found", "no such route")
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	auth := r.Group("/auth")
	auth.POST("/register", h.register)
	auth.POST("/login", h.login)
	auth.POST("/refresh", h.refresh)
	auth.POST("/logout", h.logout)

	me := r.Group("/users/me", h.authenticate(false))
	me.GET("", h.getMe)
	me.PATCH("", h.updateMe)
	me.PUT("/password", h.changeMyPassword)
	me.DELETE("", h.deleteMe)
	me.GET("/follow-requests", h.listFollowRequests)
	me.POST("/follow-requests/:id/accept", h.acceptFollowRequest)
	me.DELETE("/follow-requests/:id", h.declineFollowRequest)
	me.DELETE("/followers/:id", h.removeFollower)

	r.GET("/users/:id", h.authenticate(true), h.getProfile)
	r.GET("/users/:id/followers", h.authenticate(true), h.listFollowers)
	r.GET("/users/:id/following", h.authenticate(true), h.listFollowing)
	r.PUT("/users/:id/follow", h.authenticate(false), h.follow)
	r.DELETE("/users/:id/follow", h.authenticate(false), h.unfollow)

	admin := r.Group("/admin/users", h.authenticate(false), requireRole(models.RoleAdmin))
	admin.GET("", h.listUsers)
	admin.GET("/:id", h.adminGetUser)
	admin.PATCH("/:id/role", h.setUserRole)
	admin.DELETE("/:id", h.adminDeleteUser)

	return r
}
