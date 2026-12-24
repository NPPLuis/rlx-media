package handlers

import (
	"net/http"
	"net/netip"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/band"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100

	// idempotencyHeader identifies an action, so one that is sent again is
	// not done again.
	idempotencyHeader = "Idempotency-Key"
	// clientIPHeader holds the address of the customer's phone. The web app
	// sets it, and only the web app may reach this service.
	clientIPHeader = "X-Client-IP"
)

var (
	colorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	// firstNamePattern takes the letters of any alphabet with their accents.
	firstNamePattern = regexp.MustCompile(`^\p{L}[\p{L}\p{M} .'’-]*$`)
	slugPattern      = regexp.MustCompile(`^[a-z0-9-]{1,60}$`)
)

func init() {
	// A field this service does not know is refused, not ignored: a design
	// setting that is misspelled would otherwise be lost without a word.
	binding.EnableDecoderDisallowUnknownFields = true

	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return
	}
	// Report validation errors under the JSON field name, not the Go one.
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
	for tag, valid := range map[string]func(string) bool{
		"notblank":  func(s string) bool { return strings.TrimSpace(s) != "" },
		"oneline":   func(s string) bool { return !strings.ContainsFunc(s, unicode.IsControl) },
		"plaintext": isPlainText,
		"color":     colorPattern.MatchString,
		"icon":      func(s string) bool { return slices.Contains(band.Icons(), s) },
		"firstname": func(s string) bool { return firstNamePattern.MatchString(strings.TrimSpace(s)) },
	} {
		v.RegisterValidation(tag, func(fl validator.FieldLevel) bool { return valid(fl.Field().String()) })
	}
}

// isPlainText allows line breaks and tabs but no other control character.
// PostgreSQL cannot store some of them.
func isPlainText(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) && !strings.ContainsRune("\r\n\t", r)
	})
}

// uuidParam reads a path ID. A malformed one cannot name anything, so it is
// reported as notFound.
func uuidParam(c *gin.Context, name string, notFound error) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		fail(c, notFound)
		return uuid.Nil, false
	}
	return id, true
}

// idempotencyKey reads the header every action needs.
func idempotencyKey(c *gin.Context) (uuid.UUID, bool) {
	key, err := uuid.Parse(c.GetHeader(idempotencyHeader))
	if err != nil || key == uuid.Nil {
		respondError(c, http.StatusBadRequest, "invalid_idempotency_key", "the "+idempotencyHeader+" header must be a UUID")
		return uuid.Nil, false
	}
	return key, true
}

// clientIP returns the address of the customer's phone, or the address the
// request comes from when the web app does not say.
func clientIP(c *gin.Context) netip.Addr {
	if ip, err := netip.ParseAddr(c.GetHeader(clientIPHeader)); err == nil {
		return ip
	}
	remote, _ := netip.ParseAddrPort(c.Request.RemoteAddr)
	return remote.Addr()
}

// searchQuery reads q.
func searchQuery(c *gin.Context) (string, bool) {
	q := strings.TrimSpace(c.Query("q"))
	if !utf8.ValidString(q) || strings.ContainsFunc(q, unicode.IsControl) || utf8.RuneCountInString(q) > 100 {
		respondError(c, http.StatusBadRequest, "invalid_query", "q must be a single line of at most 100 characters")
		return "", false
	}
	return q, true
}

// pageQuery reads page and per_page.
func pageQuery(c *gin.Context) (repositories.Page, bool) {
	p := repositories.Page{Page: 1, PerPage: defaultPerPage}
	var ok bool
	if p.Page, ok = positiveQuery(c, "page", p.Page, 1<<20); !ok {
		return p, false
	}
	if p.PerPage, ok = positiveQuery(c, "per_page", p.PerPage, maxPerPage); !ok {
		return p, false
	}
	return p, true
}

func positiveQuery(c *gin.Context, key string, fallback, max int) (int, bool) {
	raw := c.Query(key)
	if raw == "" {
		return fallback, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > max {
		respondError(c, http.StatusBadRequest, "invalid_query", key+" must be a whole number between 1 and "+strconv.Itoa(max))
		return 0, false
	}
	return n, true
}
