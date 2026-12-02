package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/services"
)

func (h *Handler) follow(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	f, err := h.follows.Follow(c.Request.Context(), currentClaims(c).UserID(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newFollowView(f))
}

func (h *Handler) unfollow(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	if err := h.follows.Unfollow(c.Request.Context(), currentClaims(c).UserID(), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) acceptFollowRequest(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	f, err := h.follows.AcceptRequest(c.Request.Context(), currentClaims(c).UserID(), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, newFollowView(f))
}

func (h *Handler) declineFollowRequest(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	if err := h.follows.DeclineRequest(c.Request.Context(), currentClaims(c).UserID(), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) removeFollower(c *gin.Context) {
	id, ok := userIDParam(c)
	if !ok {
		return
	}
	if err := h.follows.RemoveFollower(c.Request.Context(), currentClaims(c).UserID(), id); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

type followLister func(c *gin.Context, filter repositories.FollowFilter) ([]repositories.FollowEntry, int64, error)

func (h *Handler) listFollowers(c *gin.Context) {
	h.listPeople(c, func(c *gin.Context, filter repositories.FollowFilter) ([]repositories.FollowEntry, int64, error) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			return nil, 0, services.ErrUserNotFound
		}
		return h.follows.Followers(c.Request.Context(), currentViewer(c), id, filter)
	})
}

func (h *Handler) listFollowing(c *gin.Context) {
	h.listPeople(c, func(c *gin.Context, filter repositories.FollowFilter) ([]repositories.FollowEntry, int64, error) {
		id, err := uuid.Parse(c.Param("id"))
		if err != nil {
			return nil, 0, services.ErrUserNotFound
		}
		return h.follows.Following(c.Request.Context(), currentViewer(c), id, filter)
	})
}

func (h *Handler) listFollowRequests(c *gin.Context) {
	h.listPeople(c, func(c *gin.Context, filter repositories.FollowFilter) ([]repositories.FollowEntry, int64, error) {
		return h.follows.Requests(c.Request.Context(), currentClaims(c).UserID(), filter)
	})
}

// listPeople reads the sort and paging query, runs list and writes the page.
func (h *Handler) listPeople(c *gin.Context, list followLister) {
	filter := repositories.FollowFilter{
		Sort:    c.DefaultQuery("sort", "-date"),
		Page:    1,
		PerPage: defaultPerPage,
	}
	if !repositories.ValidFollowSort(filter.Sort) {
		respondError(c, http.StatusBadRequest, "invalid_query", "sort must be one of date, name, optionally prefixed with - for descending")
		return
	}
	var ok bool
	if filter.Page, ok = positiveQuery(c, "page", filter.Page, 1<<20); !ok {
		return
	}
	if filter.PerPage, ok = positiveQuery(c, "per_page", filter.PerPage, maxPerPage); !ok {
		return
	}
	entries, total, err := list(c, filter)
	if err != nil {
		fail(c, err)
		return
	}
	data := make([]personView, len(entries))
	for i, e := range entries {
		data[i] = personView{ID: e.User.ID, Name: e.User.Name, AvatarURL: e.User.AvatarURL, IsPrivate: e.User.IsPrivate, Since: e.At}
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": gin.H{"page": filter.Page, "per_page": filter.PerPage, "total": total},
	})
}
