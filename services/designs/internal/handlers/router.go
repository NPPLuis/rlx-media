// Package handlers is the HTTP layer: it decodes requests, calls the
// services and encodes the responses.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/services"
)

// maxBodyBytes caps a request body: a document of at most maxDocumentBytes
// plus room for the other fields.
const maxBodyBytes = maxDocumentBytes + 64<<10

// Handler serves the designs API.
type Handler struct {
	designs *services.DesignService
	tokens  *services.TokenVerifier
}

// New builds the handler.
func New(designs *services.DesignService, tokens *services.TokenVerifier) *Handler {
	return &Handler{designs: designs, tokens: tokens}
}

// Router returns the routes. Everything but the health check needs a token.
func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), limitBody)
	r.NoRoute(func(c *gin.Context) {
		respondError(c, http.StatusNotFound, "not_found", "no such route")
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("", h.authenticate)
	api.GET("/brands/:brandId/designs", h.listDesigns)
	api.POST("/brands/:brandId/designs", h.createDesign)
	api.GET("/designs/:id", h.getDesign)
	api.PATCH("/designs/:id", h.updateDesign)
	api.DELETE("/designs/:id", h.deleteDesign)
	api.GET("/designs/:id/versions", h.listVersions)
	api.GET("/designs/:id/versions/:versionId", h.getVersion)
	api.POST("/designs/:id/versions/:versionId/restore", h.restoreVersion)

	return r
}

// limitBody refuses bodies larger than maxBodyBytes as they are read.
func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	c.Next()
}
