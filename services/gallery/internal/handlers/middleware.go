package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/services"
)

const claimsKey = "claims"

// authenticate verifies the bearer access token issued by the auth service
// and stores its claims on the context.
func (h *Handler) authenticate(c *gin.Context) {
	if c.GetHeader("Authorization") == "" {
		c.Header("WWW-Authenticate", "Bearer")
		respondError(c, http.StatusUnauthorized, "unauthenticated", "a bearer access token is required")
		return
	}
	h.optionalAuth(c)
}

// optionalAuth lets a request without a token through as a visitor. A token
// that is sent must be valid, so an expired one is reported and can be
// renewed instead of silently turning the caller into a visitor.
func (h *Handler) optionalAuth(c *gin.Context) {
	header := c.GetHeader("Authorization")
	if header == "" {
		c.Next()
		return
	}
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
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

// caller returns who the request acts for, or services.Visitor without a
// token.
func caller(c *gin.Context) services.Caller {
	claims, ok := c.Get(claimsKey)
	if !ok {
		return services.Visitor
	}
	return claims.(*services.Claims).Caller()
}
