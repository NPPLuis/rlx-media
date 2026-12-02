package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// These requests are refused before the service is asked, so they are
// answered without one.
func TestExportRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &Handler{}
	r := gin.New()
	r.GET("/projects/:id/exports", h.listExports)
	r.POST("/projects/:id/exports", h.createExport)
	r.GET("/exports/:id", h.getExport)
	r.GET("/exports/:id/file", h.downloadExport)
	r.PUT("/exports/:id/sources/:resourceId", h.putSource)
	r.PUT("/exports/:id/resource", h.setExportResource)
	r.DELETE("/exports/:id", h.deleteExport)

	const project = "/projects/01a22b10-5f3e-7d21-8c4b-2e9a7f0c3d18/exports"
	const export = "/exports/01a22b10-5f3e-7d21-8c4b-2e9a7f0c3d19"
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
		code   string
		field  string
	}{
		{"malformed project", http.MethodGet, "/projects/nope/exports", "", http.StatusNotFound, "project_not_found", ""},
		{"unknown sort", http.MethodGet, project + "?sort=status", "", http.StatusBadRequest, "invalid_query", ""},
		{"page zero", http.MethodGet, project + "?page=0", "", http.StatusBadRequest, "invalid_query", ""},
		{"export without version", http.MethodPost, project, `{}`, http.StatusUnprocessableEntity, "validation_failed", "version"},
		{"export with version zero", http.MethodPost, project, `{"version": 0}`, http.StatusUnprocessableEntity, "validation_failed", "version"},
		{"export with a text version", http.MethodPost, project, `{"version": "4"}`, http.StatusBadRequest, "invalid_body", ""},
		{"malformed export", http.MethodGet, "/exports/nope", "", http.StatusNotFound, "export_not_found", ""},
		{"malformed export file", http.MethodGet, "/exports/nope/file", "", http.StatusNotFound, "export_not_found", ""},
		{"malformed source", http.MethodPut, export + "/sources/nope", "data", http.StatusNotFound, "source_not_found", ""},
		{"source of a malformed export", http.MethodPut, "/exports/nope/sources/01a22b10-5f3e-7d21-8c4b-2e9a7f0c3d18", "data", http.StatusNotFound, "export_not_found", ""},
		{"saved without a file", http.MethodPut, export + "/resource", `{}`, http.StatusUnprocessableEntity, "validation_failed", "resource_id"},
		{"saved as a malformed file", http.MethodPut, export + "/resource", `{"resource_id": "nope"}`, http.StatusUnprocessableEntity, "validation_failed", "resource_id"},
		{"delete a malformed export", http.MethodDelete, "/exports/nope", "", http.StatusNotFound, "export_not_found", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			var body struct {
				Error errorBody `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != tt.status || body.Error.Code != tt.code {
				t.Fatalf("got %d %q, want %d %q", w.Code, body.Error.Code, tt.status, tt.code)
			}
			if tt.field != "" && body.Error.Fields[tt.field] == "" {
				t.Fatalf("fields = %v, want a message for %s", body.Error.Fields, tt.field)
			}
		})
	}
}

func TestFileName(t *testing.T) {
	tests := []struct{ in, want string }{
		{"Autumn roast, reel", "Autumn roast, reel"},
		{`Say "hi"`, "Say hi"},
		{"a/b\\c", "a b c"},
		{"line\nbreak\ttab", "line break tab"},
		{"  ", "video"},
		{"..", "video"},
		{"Café", "Café"},
	}
	for _, tt := range tests {
		if got := fileName(tt.in); got != tt.want {
			t.Errorf("fileName(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
