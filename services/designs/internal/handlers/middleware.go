package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/designs/internal/services"
)

const claimsKey = "claims"

// authenticate verifies the bearer access token issued by the auth service
// and stores its claims on the context.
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
	c.Set(claimsKey, claims)
	c.Next()
}

// caller returns who the request acts for. Every route that calls it sits
// behind authenticate.
func caller(c *gin.Context) services.Caller {
	return c.MustGet(claimsKey).(*services.Claims).Caller()
}
