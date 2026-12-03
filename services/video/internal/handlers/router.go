// Package handlers is the HTTP layer: it decodes requests, calls the
// services and encodes the responses.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/services"
)

// maxBodyBytes caps a request body: a document of at most maxDocumentBytes
// plus room for the other fields.
const maxBodyBytes = maxDocumentBytes + 64<<10

// Handler serves the video API.
type Handler struct {
	projects *services.ProjectService
	media    *services.MediaService
	exports  *services.ExportService
	tokens   *services.TokenVerifier
}

// New builds the handler.
func New(projects *services.ProjectService, media *services.MediaService, exports *services.ExportService, tokens *services.TokenVerifier) *Handler {
	return &Handler{projects: projects, media: media, exports: exports, tokens: tokens}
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

	// A source file of an export is as large as the brands service lets
	// files be; the service checks its size, so it is not under limitBody.
	r.PUT("/exports/:id/sources/:resourceId", h.authenticate, h.putSource)

	api := r.Group("", limitBody, h.authenticate)
	api.GET("/brands/:brandId/projects", h.listProjects)
	api.POST("/brands/:brandId/projects", h.createProject)
	api.GET("/brands/:brandId/media", h.listMedia)
	api.GET("/projects/:id", h.getProject)
	api.PATCH("/projects/:id", h.updateProject)
	api.DELETE("/projects/:id", h.deleteProject)
	api.GET("/projects/:id/versions", h.listVersions)
	api.GET("/projects/:id/versions/:versionId", h.getVersion)
	api.POST("/projects/:id/versions/:versionId/restore", h.restoreVersion)
	api.GET("/projects/:id/exports", h.listExports)
	api.POST("/projects/:id/exports", h.createExport)
	api.GET("/exports/:id", h.getExport)
	api.GET("/exports/:id/file", h.downloadExport)
	api.PUT("/exports/:id/resource", h.setExportResource)
	api.DELETE("/exports/:id", h.deleteExport)

	return r
}

// limitBody refuses bodies larger than maxBodyBytes as they are read.
func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	c.Next()
}
