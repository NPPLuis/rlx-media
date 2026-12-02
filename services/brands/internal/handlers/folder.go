package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/services"
)

func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("foldername", func(fl validator.FieldLevel) bool {
			_, ok := services.CleanFolderName(fl.Field().String())
			return ok
		})
		v.RegisterValidation("filename", func(fl validator.FieldLevel) bool {
			_, ok := services.CleanResourceName(fl.Field().String())
			return ok
		})
		v.RegisterValidation("tag", func(fl validator.FieldLevel) bool {
			_, ok := services.NormalizeTag(fl.Field().String())
			return ok
		})
	}
}

// nullableID is a JSON field that can be absent (no change), null (the top
// of the library) or a UUID. A value that is neither sets Invalid, so the
// handler can report it as a field error.
type nullableID struct {
	Set     bool
	ID      *uuid.UUID
	Invalid bool
}

// UnmarshalJSON implements json.Unmarshaler. encoding/json calls it for null
// too, which is what tells null apart from a missing field.
func (n *nullableID) UnmarshalJSON(raw []byte) error {
	n.Set = true
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		n.Invalid = true
		return nil
	}
	id, err := uuid.Parse(s)
	if err != nil {
		n.Invalid = true
		return nil
	}
	n.ID = &id
	return nil
}

// update turns the field into a service move: nil for no change.
func (n nullableID) update() *uuid.NullUUID {
	if !n.Set {
		return nil
	}
	if n.ID == nil {
		return &uuid.NullUUID{}
	}
	return &uuid.NullUUID{UUID: *n.ID, Valid: true}
}

// folderScopeQuery reads a folder query parameter: absent for every folder,
// "root" for the top of the library, or a folder ID.
func folderScopeQuery(c *gin.Context, key string) (repositories.FolderScope, bool) {
	raw := c.Query(key)
	switch raw {
	case "":
		return repositories.FolderScope{All: true}, true
	case "root":
		return repositories.FolderScope{}, true
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		respondError(c, http.StatusBadRequest, "invalid_query", key+" must be root or a folder ID")
		return repositories.FolderScope{}, false
	}
	return repositories.FolderScope{ID: &id}, true
}

type createFolderRequest struct {
	Name     string     `json:"name" binding:"required,notblank,foldername"`
	ParentID nullableID `json:"parent_id"`
}

type updateFolderRequest struct {
	Name     *string    `json:"name" binding:"omitnil,notblank,foldername"`
	ParentID nullableID `json:"parent_id"`
}

func (h *Handler) listFolders(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	filter := repositories.FolderFilter{
		Query: strings.TrimSpace(c.Query("q")),
		Sort:  c.DefaultQuery("sort", "name"),
	}
	if !repositories.ValidFolderSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of name, created_at, updated_at, optionally prefixed with - for descending")
		return
	}
	if filter.Parent, ok = folderScopeQuery(c, "parent"); !ok {
		return
	}
	if filter.Page, ok = pageQuery(c); !ok {
		return
	}
	rows, total, err := h.folders.List(c.Request.Context(), caller(c), brandID, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]folderView, len(rows))
	for i := range rows {
		data[i] = newFolderView(&rows[i])
	}
	listResponse(c, data, filter.Page, total)
}

func (h *Handler) createFolder(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	var req createFolderRequest
	if !bind(c, &req) {
		return
	}
	if req.ParentID.Invalid {
		respondInvalid(c, map[string]string{"parent_id": "must be a folder ID or null"})
		return
	}
	folder, err := h.folders.Create(c.Request.Context(), caller(c), brandID, req.Name, req.ParentID.ID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newFolderDetailView(folder))
}

func (h *Handler) getFolder(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := folderIDParam(c)
	if !ok {
		return
	}
	folder, err := h.folders.Get(c.Request.Context(), caller(c), brandID, id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newFolderDetailView(folder))
}

func (h *Handler) updateFolder(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := folderIDParam(c)
	if !ok {
		return
	}
	var req updateFolderRequest
	if !bind(c, &req) {
		return
	}
	if req.ParentID.Invalid {
		respondInvalid(c, map[string]string{"parent_id": "must be a folder ID or null"})
		return
	}
	folder, err := h.folders.Update(c.Request.Context(), caller(c), brandID, id, services.FolderUpdate{
		Name:   req.Name,
		Parent: req.ParentID.update(),
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newFolderDetailView(folder))
}

func (h *Handler) deleteFolder(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	id, ok := folderIDParam(c)
	if !ok {
		return
	}
	if err := h.folders.Delete(c.Request.Context(), caller(c), brandID, id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func folderIDParam(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("folderId"))
	if err != nil {
		fail(c, services.ErrFolderNotFound)
		return uuid.Nil, false
	}
	return id, true
}
