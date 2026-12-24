package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/apple"
)

// Apple Wallet's own requests, as in
// https://developer.apple.com/documentation/walletpasses/adding-a-web-service-to-update-passes.
// It looks at nothing but the status of an answer.

// deviceName matches what Apple names a device or sends as its push token.
var deviceName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,200}$`)

type registerRequest struct {
	PushToken string `json:"pushToken"`
}

type logRequestBody struct {
	Logs []string `json:"logs"`
}

// applePassID reads which card a request is about and how it proves itself.
func applePassID(c *gin.Context) services.ApplePassID {
	token, _ := strings.CutPrefix(c.GetHeader("Authorization"), "ApplePass ")
	return services.ApplePassID{PassType: c.Param("passType"), Serial: c.Param("serial"), Token: token}
}

func (h *Handler) getApplePass(c *gin.Context) {
	pass, err := h.wallets.ApplePass(c.Request.Context(), c.Param("token"))
	if err != nil {
		fail(c, err)
		return
	}
	respondPass(c, pass)
}

func respondPass(c *gin.Context, pass []byte) {
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, apple.ContentType, pass)
}

func (h *Handler) registerDevice(c *gin.Context) {
	var req registerRequest
	// Apple may add fields, so this one is not strict about them.
	if err := json.NewDecoder(c.Request.Body).Decode(&req); err != nil || !deviceName.MatchString(req.PushToken) || !deviceName.MatchString(c.Param("device")) {
		respondError(c, http.StatusBadRequest, "invalid_body", "the device and its pushToken are required")
		return
	}
	fresh, err := h.wallets.RegisterDevice(c.Request.Context(), c.Param("device"), applePassID(c), req.PushToken)
	if err != nil {
		fail(c, err)
		return
	}
	status := http.StatusOK
	if fresh {
		status = http.StatusCreated
	}
	c.Status(status)
}

func (h *Handler) unregisterDevice(c *gin.Context) {
	if err := h.wallets.UnregisterDevice(c.Request.Context(), c.Param("device"), applePassID(c)); err != nil {
		fail(c, err)
		return
	}
	c.Status(http.StatusOK)
}

func (h *Handler) listChangedPasses(c *gin.Context) {
	serials, tag, err := h.wallets.ChangedPasses(c.Request.Context(), c.Param("device"), c.Param("passType"), c.Query("passesUpdatedSince"))
	if err != nil {
		fail(c, err)
		return
	}
	if len(serials) == 0 {
		c.Status(http.StatusNoContent)
		return
	}
	c.JSON(http.StatusOK, gin.H{"serialNumbers": serials, "lastUpdated": tag})
}

func (h *Handler) getUpdatedPass(c *gin.Context) {
	// A header that is missing or not a date asks for the pass as it is.
	since, _ := http.ParseTime(c.GetHeader("If-Modified-Since"))
	pass, made, err := h.wallets.UpdatedPass(c.Request.Context(), applePassID(c), since)
	if err != nil {
		fail(c, err)
		return
	}
	if pass == nil {
		c.Status(http.StatusNotModified)
		return
	}
	c.Header("Last-Modified", made.Format(http.TimeFormat))
	respondPass(c, pass)
}

func (h *Handler) logApple(c *gin.Context) {
	var body logRequestBody
	if err := json.NewDecoder(c.Request.Body).Decode(&body); err == nil {
		h.wallets.LogApple(body.Logs)
	}
	c.Status(http.StatusOK)
}
