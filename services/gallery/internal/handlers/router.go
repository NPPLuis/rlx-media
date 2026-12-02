// Package handlers is the HTTP layer: it decodes requests, calls the
// services and encodes the responses.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/services"
)

// maxBodyBytes caps a request body: a document of at most maxDocumentBytes
// plus room for the other fields.
const maxBodyBytes = maxDocumentBytes + 64<<10

// Handler serves the gallery API.
type Handler struct {
	templates *services.TemplateService
	tokens    *services.TokenVerifier
}

// New builds the handler.
func New(templates *services.TemplateService, tokens *services.TokenVerifier) *Handler {
	return &Handler{templates: templates, tokens: tokens}
}

// Router returns the routes. Reading the gallery is open to visitors;
// changing it needs a token.
func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), limitBody)
	r.NoRoute(func(c *gin.Context) {
		respondError(c, http.StatusNotFound, "not_found", "no such route")
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	public := r.Group("", h.optionalAuth)
	public.GET("/templates", h.listTemplates)
	public.GET("/templates/:id", h.getTemplate)
	public.GET("/categories", h.listCategories)
	public.GET("/tags", h.listTags)

	api := r.Group("", h.authenticate)
	api.POST("/templates", h.publishTemplate)
	api.PATCH("/templates/:id", h.updateTemplate)
	api.DELETE("/templates/:id", h.deleteTemplate)
	api.PUT("/templates/:id/like", h.likeTemplate)
	api.DELETE("/templates/:id/like", h.unlikeTemplate)
	api.GET("/designs/:designId/template", h.designTemplate)

	return r
}

// limitBody refuses bodies larger than maxBodyBytes as they are read.
func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	c.Next()
}
