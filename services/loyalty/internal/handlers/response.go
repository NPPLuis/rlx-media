package handlers

import (
	"errors"
	"log/slog"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
)

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func respondError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": errorBody{Code: code, Message: message}})
}

func respondInvalid(c *gin.Context, fields map[string]string) {
	c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": errorBody{
		Code:    "validation_failed",
		Message: "some fields are invalid",
		Fields:  fields,
	}})
}

// responses maps the errors of the services to what the client gets.
var responses = []struct {
	err    error
	status int
	code   string
}{
	{services.ErrInvalidToken, http.StatusUnauthorized, "invalid_token"},
	{services.ErrNotApplePass, http.StatusUnauthorized, "invalid_token"},
	{services.ErrForbidden, http.StatusForbidden, "forbidden"},
	{services.ErrNotYours, http.StatusForbidden, "not_yours"},
	{services.ErrInviteNotFound, http.StatusNotFound, "invite_not_found"},
	{services.ErrDeviceNotFound, http.StatusNotFound, "device_not_found"},
	{services.ErrTooManyDevices, http.StatusConflict, "too_many_devices"},
	{services.ErrBrandNotFound, http.StatusNotFound, "brand_not_found"},
	{services.ErrProgramNotFound, http.StatusNotFound, "program_not_found"},
	{services.ErrCardNotFound, http.StatusNotFound, "card_not_found"},
	{services.ErrEventNotFound, http.StatusNotFound, "event_not_found"},
	{services.ErrRewardNotFound, http.StatusNotFound, "reward_not_found"},
	{services.ErrImageNotFound, http.StatusNotFound, "image_not_found"},
	{services.ErrPictureNotFound, http.StatusNotFound, "picture_not_found"},
	{services.ErrImageTooLarge, http.StatusRequestEntityTooLarge, "image_too_large"},
	{services.ErrVersionConflict, http.StatusConflict, "version_conflict"},
	{services.ErrProgramNotActive, http.StatusConflict, "program_not_active"},
	{services.ErrDailyLimit, http.StatusConflict, "daily_limit_reached"},
	{services.ErrNoReward, http.StatusConflict, "no_reward"},
	{services.ErrAlreadyUndone, http.StatusConflict, "already_undone"},
	{services.ErrUndoExpired, http.StatusConflict, "undo_expired"},
	{services.ErrNotLatest, http.StatusConflict, "not_latest"},
	{services.ErrIdempotencyConflict, http.StatusConflict, "idempotency_conflict"},
	{services.ErrTooManyCards, http.StatusTooManyRequests, "too_many_cards"},
	{services.ErrTooManyLookups, http.StatusTooManyRequests, "too_many_lookups"},
	{services.ErrWalletNotConfigured, http.StatusServiceUnavailable, "not_configured"},
	{services.ErrWalletUnavailable, http.StatusServiceUnavailable, "wallet_unavailable"},
	{services.ErrWalletRefused, http.StatusBadGateway, "wallet_refused"},
	{services.ErrTooManySaves, http.StatusTooManyRequests, "too_many_saves"},
}

// fail maps a service error to its HTTP response.
func fail(c *gin.Context, err error) {
	if errors.Is(err, services.ErrBackToDraft) {
		respondInvalid(c, map[string]string{"status": "cannot go back to draft"})
		return
	}
	for _, r := range responses {
		if errors.Is(err, r.err) {
			respondError(c, r.status, r.code, r.err.Error())
			return
		}
	}
	slog.Error("request failed", "method", c.Request.Method, "route", c.FullPath(), "error", err)
	respondError(c, http.StatusInternalServerError, "internal_error", "something went wrong")
}

// bind decodes and validates the JSON body. It writes the error response and
// returns false when the body is not acceptable. Fields that dst holds
// already keep their value when the body leaves them out.
func bind(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	if err == nil {
		return true
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		respondError(c, http.StatusRequestEntityTooLarge, "body_too_large", "the request body is too large")
		return false
	}
	respondUnbound(c, err)
	return false
}

// respondUnbound answers a body that could not be decoded or is not valid.
func respondUnbound(c *gin.Context, err error) {
	var invalid validator.ValidationErrors
	if errors.As(err, &invalid) {
		respondInvalid(c, fieldErrors(invalid))
		return
	}
	respondError(c, http.StatusBadRequest, "invalid_body", "the request body must be valid JSON matching the documented shape")
}

// fieldErrors keys each problem by its JSON field name.
func fieldErrors(invalid validator.ValidationErrors) map[string]string {
	fields := make(map[string]string, len(invalid))
	for _, fe := range invalid {
		path := fe.Namespace()
		if _, rest, found := strings.Cut(path, "."); found {
			path = rest
		}
		fields[path] = fieldMessage(fe)
	}
	return fields
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		if fe.Kind() == reflect.Bool {
			return "must be accepted"
		}
		return "is required"
	case "ltefield":
		return "must not be more than stamps_required"
	case "min":
		return "must be at least " + fe.Param() + unit(fe.Kind())
	case "max":
		return "must be at most " + fe.Param() + unit(fe.Kind())
	case "eq":
		return "must be " + fe.Param()
	case "oneof":
		return "must be one of " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "notblank":
		return "must not be blank"
	case "oneline":
		return "must be a single line of text"
	case "plaintext":
		return "must be plain text"
	case "color":
		return "must be a color such as #1f6f4a"
	case "icon":
		return "must be one of the icons of the service"
	case "timezone":
		return "must be a time zone such as Europe/Bucharest"
	case "http_url":
		return "must be an address that starts with http:// or https://"
	case "firstname":
		return "must be a name made of letters, spaces, hyphens, dots and apostrophes"
	}
	return "is invalid"
}

// unit says what a limit counts.
func unit(kind reflect.Kind) string {
	switch kind {
	case reflect.String:
		return " characters"
	case reflect.Slice:
		return " items"
	}
	return ""
}

func listResponse[T any](c *gin.Context, data []T, p repositories.Page, total int64) {
	if data == nil {
		data = []T{}
	}
	c.JSON(http.StatusOK, gin.H{
		"data": data,
		"meta": gin.H{"page": p.Page, "per_page": p.PerPage, "total": total},
	})
}
