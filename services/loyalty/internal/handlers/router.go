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
// and texts. The routes that take images have limits of their own.
const maxBodyBytes = 64 << 10

// Handler serves the loyalty API.
type Handler struct {
	programs  *services.ProgramService
	pictures  *services.PictureService
	cards     *services.CardService
	wallets   *services.WalletService
	team      *services.TeamService
	tokens    *services.TokenVerifier
	addresses services.Addresses
}

// New builds the handler.
func New(programs *services.ProgramService, pictures *services.PictureService, cards *services.CardService, wallets *services.WalletService, team *services.TeamService, tokens *services.TokenVerifier, addresses services.Addresses) *Handler {
	return &Handler{programs: programs, pictures: pictures, cards: cards, wallets: wallets, team: team, tokens: tokens, addresses: addresses}
}

// Router returns the routes. Everything but the health check, the routes under
// /public and Apple Wallet's needs the token of an account, or under /team that
// of a phone.
func (h *Handler) Router() *gin.Engine {
	r := gin.New()
	r.Use(logRequest, recoverPanic)
	r.NoRoute(func(c *gin.Context) {
		respondError(c, http.StatusNotFound, "not_found", "no such route")
	})

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	r.GET("/capabilities", h.authenticate, h.capabilities)

	uploads := r.Group("/brands/:brandId/program", h.authenticate)
	uploads.PUT("/images/:kind", limitBody(maxImageBody), h.setImage)
	uploads.POST("/preview", limitBody(maxPreviewBody), h.previewBand)

	api := r.Group("/brands/:brandId", limitBody(maxBodyBytes), h.authenticate)
	api.GET("/program", h.getProgram)
	api.PUT("/program", h.saveProgram)
	api.DELETE("/program", h.deleteProgram)
	api.GET("/program/images/:kind", h.getImage)
	api.DELETE("/program/images/:kind", h.removeImage)
	api.GET("/program/pictures/:name", h.getPicture)
	api.GET("/loyalty-stats", h.getStats)
	api.GET("/wallets", h.getWallets)
	api.GET("/cards", h.listCards)
	api.GET("/cards/:code", h.getCard)
	api.DELETE("/cards/:code", h.deleteCard)
	api.POST("/cards/:code/stamps", h.stampCard)
	api.POST("/cards/:code/claims", h.claimReward)
	api.POST("/card-events/:id/undo", h.undoEvent)
	api.GET("/team-devices", h.listTeamDevices)
	api.POST("/team-devices", h.inviteTeamDevice)
	api.DELETE("/team-devices/:id", h.removeTeamDevice)

	// The phones of a brand's team. This is all they can ask.
	phone := r.Group("/team", limitBody(maxBodyBytes), h.authenticateDevice)
	phone.GET("", h.getPhone)
	phone.DELETE("", h.leaveTeam)
	phone.GET("/cards/:code", h.getCard)
	phone.POST("/cards/:code/stamps", h.stampCard)
	phone.POST("/cards/:code/claims", h.claimReward)
	phone.POST("/card-events/:id/undo", h.undoEvent)

	// Customers have no account. What lets one into a card is the token in
	// its address.
	public := r.Group("/public", limitBody(maxBodyBytes))
	public.GET("/programs/:slug", h.getPublicProgram)
	public.GET("/programs/:slug/images/:version/:name", h.getPublicPicture)
	public.POST("/programs/:slug/cards", h.joinProgram)
	public.GET("/cards/:token", h.getCustomerCard)
	public.DELETE("/cards/:token", h.deleteCustomerCard)
	public.POST("/cards/:token/google", h.saveToGoogle)
	public.GET("/cards/:token/apple", h.getApplePass)
	public.POST("/team-devices", h.joinTeam)

	// Devices with a card in Apple Wallet, which picks these paths itself.
	devices := r.Group("/apple/v1", limitBody(maxBodyBytes))
	devices.POST("/devices/:device/registrations/:passType/:serial", h.registerDevice)
	devices.DELETE("/devices/:device/registrations/:passType/:serial", h.unregisterDevice)
	devices.GET("/devices/:device/registrations/:passType", h.listChangedPasses)
	devices.GET("/passes/:passType/:serial", h.getUpdatedPass)
	devices.POST("/log", h.logApple)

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

// limitBody refuses bodies larger than max bytes as they are read.
func limitBody(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		c.Next()
	}
}
