// Package handlers is the HTTP layer: it decodes requests, calls the
// services and encodes the responses.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/services"
)

// maxBodyBytes caps a request body: a prompt of at most 4096 characters,
// up to four bytes each, plus room for the other fields.
const maxBodyBytes = 64 << 10

// Handler serves the AI API.
type Handler struct {
	jobs   *services.JobService
	tokens *services.TokenVerifier
}

// New builds the handler.
func New(jobs *services.JobService, tokens *services.TokenVerifier) *Handler {
	return &Handler{jobs: jobs, tokens: tokens}
}

// Router returns the routes. Everything but the health check needs a token.
func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.NoRoute(func(c *gin.Context) {
		respondError(c, http.StatusNotFound, "not_found", "no such route")
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("", limitBody, h.authenticate)
	api.GET("/capabilities", h.capabilities)
	api.GET("/brands/:brandId/jobs", h.listJobs)
	api.POST("/brands/:brandId/jobs", h.createJob)
	api.GET("/jobs/:id", h.getJob)
	api.GET("/jobs/:id/file", h.downloadJob)
	api.PUT("/jobs/:id/resource", h.setJobResource)
	api.DELETE("/jobs/:id", h.deleteJob)
	// A handed-over file is far larger than maxBodyBytes; the service caps
	// it at the size announced when the job was made.
	r.PUT("/jobs/:id/source", h.authenticate, h.putJobSource)

	return r
}

// limitBody refuses bodies larger than maxBodyBytes as they are read.
func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	c.Next()
}
