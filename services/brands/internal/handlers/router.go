// Package handlers is the HTTP layer: it decodes requests, calls the
// services and encodes the responses.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/services"
)

// Handler serves the brands API.
type Handler struct {
	brands         *services.BrandService
	resources      *services.ResourceService
	folders        *services.FolderService
	collaborators  *services.CollaboratorService
	tokens         *services.TokenVerifier
	maxUploadBytes int64
	maxLogoBytes   int64
}

// Limits caps the size of uploaded files.
type Limits struct {
	MaxUploadBytes int64
	MaxLogoBytes   int64
}

// New builds the handler.
func New(brands *services.BrandService, resources *services.ResourceService, folders *services.FolderService, collaborators *services.CollaboratorService, tokens *services.TokenVerifier, limits Limits) *Handler {
	return &Handler{
		brands:         brands,
		resources:      resources,
		folders:        folders,
		collaborators:  collaborators,
		tokens:         tokens,
		maxUploadBytes: limits.MaxUploadBytes,
		maxLogoBytes:   limits.MaxLogoBytes,
	}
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

	api := r.Group("", h.authenticate)
	api.GET("/stats", h.stats)

	brands := api.Group("/brands")
	brands.GET("", h.listBrands)
	brands.POST("", h.createBrand)
	brands.GET("/:id", h.getBrand)
	brands.PATCH("/:id", h.updateBrand)
	brands.DELETE("/:id", h.deleteBrand)

	brands.GET("/:id/logo", h.getLogo)
	brands.PUT("/:id/logo", h.setLogo)
	brands.DELETE("/:id/logo", h.removeLogo)

	brands.GET("/:id/resources", h.listResources)
	brands.POST("/:id/resources", h.uploadResource)
	brands.GET("/:id/resources/:resourceId/file", h.downloadResource)
	brands.GET("/:id/resources/:resourceId/thumbnail", h.getThumbnail)
	brands.PATCH("/:id/resources/:resourceId", h.updateResource)
	brands.DELETE("/:id/resources/:resourceId", h.deleteResource)
	brands.POST("/:id/resources/:resourceId/tags", h.addTag)
	brands.DELETE("/:id/resources/:resourceId/tags/:tag", h.removeTag)
	brands.GET("/:id/tags", h.listTags)

	brands.GET("/:id/folders", h.listFolders)
	brands.POST("/:id/folders", h.createFolder)
	brands.GET("/:id/folders/:folderId", h.getFolder)
	brands.PATCH("/:id/folders/:folderId", h.updateFolder)
	brands.DELETE("/:id/folders/:folderId", h.deleteFolder)

	brands.GET("/:id/collaborators", h.listCollaborators)
	brands.POST("/:id/collaborators", h.addCollaborator)
	brands.PATCH("/:id/collaborators/:userId", h.setCollaboratorRole)
	brands.DELETE("/:id/collaborators/:userId", h.removeCollaborator)

	return r
}
