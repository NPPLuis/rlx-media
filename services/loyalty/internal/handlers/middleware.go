package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

const (
	callerKey = "caller"
	deviceKey = "device"
)

// authenticate verifies the bearer access token issued by the auth service
// and stores who it belongs to on the context.
func (h *Handler) authenticate(c *gin.Context) {
	scheme, token, found := strings.Cut(c.GetHeader("Authorization"), " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
		c.Header("WWW-Authenticate", "Bearer")
		respondError(c, http.StatusUnauthorized, "unauthenticated", "a bearer access token is required")
		return
	}
	claims, err := h.tokens.ParseAccess(strings.TrimSpace(token))
	if err != nil {
		c.Header("WWW-Authenticate", `Bearer error="invalid_token"`)
		fail(c, err)
		return
	}
	c.Set(callerKey, claims.Caller())
	c.Next()
}

// authenticateDevice finds the phone of a team by its token and stores it on
// the context.
func (h *Handler) authenticateDevice(c *gin.Context) {
	token, found := strings.CutPrefix(c.GetHeader("Authorization"), "Device ")
	if !found || token == "" {
		respondError(c, http.StatusUnauthorized, "unauthenticated", "the token of a phone is required")
		return
	}
	device, err := h.team.Authenticate(c.Request.Context(), token)
	if err != nil {
		fail(c, err)
		return
	}
	c.Set(callerKey, services.DeviceCaller(device))
	c.Set(deviceKey, device)
	c.Next()
}

// caller returns who the request acts for. Every route that calls it sits
// behind authenticate or authenticateDevice.
func caller(c *gin.Context) services.Caller {
	return c.MustGet(callerKey).(services.Caller)
}

// brandOf returns the brand a request is about: the one of the phone that
// sends it, or else the one in the path.
func brandOf(c *gin.Context) (uuid.UUID, bool) {
	if brand := caller(c).Brand; brand != uuid.Nil {
		return brand, true
	}
	return uuidParam(c, "brandId", services.ErrBrandNotFound)
}
