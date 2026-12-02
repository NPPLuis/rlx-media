package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/services"
)

func TestFail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantFields map[string]string
	}{
		{"missing project", services.ErrProjectNotFound, http.StatusNotFound, "project_not_found", nil},
		{"missing brand", services.ErrBrandNotFound, http.StatusNotFound, "brand_not_found", nil},
		{"role too low", services.ErrForbidden, http.StatusForbidden, "forbidden", nil},
		{"stale save", services.ErrVersionConflict, http.StatusConflict, "version_conflict", nil},
		{"bad token", services.ErrInvalidToken, http.StatusUnauthorized, "invalid_token", nil},
		{"timeline rules", fmt.Errorf("create: %w", &services.DocumentError{Fields: map[string]string{
			"document.tracks[0].items[0].end": "must be after start",
		}}), http.StatusUnprocessableEntity, "validation_failed", map[string]string{
			"document.tracks[0].items[0].end": "must be after start",
		}},
		{"missing export", services.ErrExportNotFound, http.StatusNotFound, "export_not_found", nil},
		{"file not used", services.ErrSourceNotFound, http.StatusNotFound, "source_not_found", nil},
		{"export running", services.ErrExportUnfinished, http.StatusConflict, "export_in_progress", nil},
		{"files already in", services.ErrExportNotWaiting, http.StatusConflict, "export_not_waiting", nil},
		{"not rendered yet", services.ErrExportNotDone, http.StatusConflict, "export_not_done", nil},
		{"saved twice", services.ErrAlreadySaved, http.StatusConflict, "already_saved", nil},
		{"wrong file size", services.ErrSourceSize, http.StatusUnprocessableEntity, "validation_failed", map[string]string{
			"file": "is not the size the brands service announced",
		}},
		{"internal", errors.New("connection refused to db at 10.0.0.3"), http.StatusInternalServerError, "internal_error", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/projects/x", nil)
			fail(c, tt.err)
			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			var body struct {
				Error errorBody `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", body.Error.Code, tt.wantCode)
			}
			if body.Error.Message == "connection refused to db at 10.0.0.3" {
				t.Fatal("leaked the internal error")
			}
			assertFields(t, body.Error.Fields, tt.wantFields)
		})
	}
}
