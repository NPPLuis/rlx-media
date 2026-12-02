package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/services"
)

type addCollaboratorRequest struct {
	Email string `json:"email" binding:"required,email,max=254"`
	Role  string `json:"role" binding:"required,oneof=editor viewer"`
}

type collaboratorRoleRequest struct {
	Role string `json:"role" binding:"required,oneof=editor viewer"`
}

func (h *Handler) listCollaborators(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	page, ok := pageQuery(c)
	if !ok {
		return
	}
	rows, total, err := h.collaborators.List(c.Request.Context(), caller(c), brandID, page)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]collaboratorView, len(rows))
	for i := range rows {
		data[i] = newCollaboratorView(&rows[i])
	}
	listResponse(c, data, page, total)
}

func (h *Handler) addCollaborator(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	var req addCollaboratorRequest
	if !bind(c, &req) {
		return
	}
	row, err := h.collaborators.Add(c.Request.Context(), caller(c), brandID, req.Email, req.Role)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, newCollaboratorView(row))
}

func (h *Handler) setCollaboratorRole(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	userID, ok := userIDParam(c)
	if !ok {
		return
	}
	var req collaboratorRoleRequest
	if !bind(c, &req) {
		return
	}
	row, err := h.collaborators.SetRole(c.Request.Context(), caller(c), brandID, userID, req.Role)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newCollaboratorView(row))
}

func (h *Handler) removeCollaborator(c *gin.Context) {
	brandID, ok := brandIDParam(c)
	if !ok {
		return
	}
	userID, ok := userIDParam(c)
	if !ok {
		return
	}
	if err := h.collaborators.Remove(c.Request.Context(), caller(c), brandID, userID); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func userIDParam(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("userId"))
	if err != nil {
		fail(c, services.ErrCollaboratorNotFound)
		return uuid.Nil, false
	}
	return id, true
}
