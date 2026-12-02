package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/services"
)

const claimsKey = "claims"

// authenticate verifies the bearer token and stores its claims on the
// context. When optional is true a request without a token passes through as
// a visitor, but a token that is present must still be valid.
func (h *Handler) authenticate(optional bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" && optional {
			c.Next()
			return
		}
		scheme, token, found := strings.Cut(header, " ")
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
}

// requireRole rejects authenticated users whose token carries another role.
func requireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if claims := currentClaims(c); claims == nil || claims.Role != role {
			respondError(c, http.StatusForbidden, "forbidden", "you do not have access to this resource")
			return
		}
		c.Next()
	}
}

// currentClaims returns the caller's claims, or nil for a visitor.
func currentClaims(c *gin.Context) *services.Claims {
	if v, ok := c.Get(claimsKey); ok {
		return v.(*services.Claims)
	}
	return nil
}

// currentViewer returns the caller as a services.Viewer; a visitor is the
// zero value.
func currentViewer(c *gin.Context) services.Viewer {
	claims := currentClaims(c)
	if claims == nil {
		return services.Viewer{}
	}
	return services.Viewer{ID: claims.UserID(), Role: claims.Role}
}
