// Package handlers is the HTTP layer: it decodes requests, calls the
// services and encodes the responses.
package handlers

import (
	"log/slog"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

// maxBodyBytes caps a request body. The largest is a program with its style
// and texts.
const maxBodyBytes = 64 << 10

// Handler serves the loyalty API.
type Handler struct {
	programs *services.ProgramService
	cards    *services.CardService
	tokens   *services.TokenVerifier
}

// New builds the handler.
func New(programs *services.ProgramService, cards *services.CardService, tokens *services.TokenVerifier) *Handler {
	return &Handler{programs: programs, cards: cards, tokens: tokens}
}

// Router returns the routes. Everything but the health check and the
// customers' routes under /public needs a token.
func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(logRequest, recoverPanic, limitBody)
	r.NoRoute(func(c *gin.Context) {
		respondError(c, http.StatusNotFound, "not_found", "no such route")
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	api := r.Group("/brands/:brandId", h.authenticate)
	api.GET("/program", h.getProgram)
	api.PUT("/program", h.saveProgram)
	api.GET("/loyalty-stats", h.getStats)
	api.GET("/cards", h.listCards)
	api.GET("/cards/:code", h.getCard)
	api.DELETE("/cards/:code", h.deleteCard)
	api.POST("/cards/:code/stamps", h.stampCard)
	api.POST("/cards/:code/claims", h.claimReward)
	api.POST("/card-events/:id/undo", h.undoEvent)

	// Customers have no account. What lets one into a card is the token in
	// its address.
	public := r.Group("/public")
	public.GET("/programs/:slug", h.getPublicProgram)
	public.POST("/programs/:slug/cards", h.joinProgram)
	public.GET("/cards/:token", h.getCustomerCard)
	public.DELETE("/cards/:token", h.deleteCustomerCard)

	return r
}

// logRequest logs the route a request matched and never its address, which
// can hold the token of a customer's card or a name someone searched for.
func logRequest(c *gin.Context) {
	start := time.Now()
	c.Next()
	slog.Info("request", "method", c.Request.Method, "route", c.FullPath(),
		"status", c.Writer.Status(), "duration", time.Since(start).Round(time.Microsecond).String())
}

// recoverPanic answers a request whose handler panicked. gin's own logging is
// off, because it writes the whole request, with its address, when the
// connection to the client breaks.
var recoverPanic = gin.CustomRecoveryWithWriter(nil, func(c *gin.Context, cause any) {
	slog.Error("request panicked", "method", c.Request.Method, "route", c.FullPath(), "cause", cause, "stack", string(debug.Stack()))
	respondError(c, http.StatusInternalServerError, "internal_error", "something went wrong")
})

// limitBody refuses bodies larger than maxBodyBytes as they are read.
func limitBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	c.Next()
}
