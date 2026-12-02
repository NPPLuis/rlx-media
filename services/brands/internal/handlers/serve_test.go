package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestServeFileRanges(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const body = "0123456789abcdefghij"
	uploaded := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		header     map[string]string
		wantStatus int
		wantBody   string
		wantRange  string
	}{
		{"whole file", nil, http.StatusOK, body, ""},
		{"first bytes", map[string]string{"Range": "bytes=0-3"}, http.StatusPartialContent, "0123", "bytes 0-3/20"},
		{"open end", map[string]string{"Range": "bytes=15-"}, http.StatusPartialContent, "fghij", "bytes 15-19/20"},
		{"suffix", map[string]string{"Range": "bytes=-2"}, http.StatusPartialContent, "ij", "bytes 18-19/20"},
		{"past the end", map[string]string{"Range": "bytes=50-60"}, http.StatusRequestedRangeNotSatisfiable, "", ""},
		{"not modified", map[string]string{"If-Modified-Since": uploaded.Add(time.Hour).Format(http.TimeFormat)}, http.StatusNotModified, "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/file", nil)
			for k, v := range tt.header {
				c.Request.Header.Set(k, v)
			}
			serveFile(c, strings.NewReader(body), "video/mp4", uploaded, map[string]string{
				"Content-Disposition": `attachment; filename="clip.mp4"`,
			})
			// The engine flushes a header-only answer after the handler; do it here.
			c.Writer.WriteHeaderNow()
			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantStatus == http.StatusOK || tt.wantStatus == http.StatusPartialContent {
				if got := w.Body.String(); got != tt.wantBody {
					t.Errorf("body = %q, want %q", got, tt.wantBody)
				}
				if got := w.Header().Get("Content-Type"); got != "video/mp4" {
					t.Errorf("content type = %q", got)
				}
				if got := w.Header().Get("Accept-Ranges"); got != "bytes" {
					t.Errorf("accept-ranges = %q", got)
				}
				if got := w.Header().Get("Content-Disposition"); got == "" {
					t.Error("content disposition dropped")
				}
			}
			if got := w.Header().Get("Content-Range"); got != tt.wantRange && tt.wantRange != "" {
				t.Errorf("content range = %q, want %q", got, tt.wantRange)
			}
		})
	}
}
