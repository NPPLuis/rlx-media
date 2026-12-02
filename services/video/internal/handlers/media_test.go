package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// The query is checked before the service is asked, so these requests are
// answered without one.
func TestListMediaQuery(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := &Handler{}
	r := gin.New()
	r.GET("/brands/:brandId/media", h.listMedia)

	const brand = "/brands/01a226f8-6a08-7c32-a783-403cff4dc1f2/media"
	tests := []struct {
		name   string
		path   string
		status int
		code   string
	}{
		{"malformed brand", "/brands/nope/media", http.StatusNotFound, "brand_not_found"},
		{"unknown kind", brand + "?kind=document", http.StatusBadRequest, "invalid_query"},
		{"unknown sort", brand + "?sort=created_at", http.StatusBadRequest, "invalid_query"},
		{"sort by a column name", brand + "?sort=-resource_id", http.StatusBadRequest, "invalid_query"},
		{"page zero", brand + "?page=0", http.StatusBadRequest, "invalid_query"},
		{"too many per page", brand + "?per_page=101", http.StatusBadRequest, "invalid_query"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
			var body struct {
				Error errorBody `json:"error"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != tt.status || body.Error.Code != tt.code {
				t.Fatalf("got %d %q, want %d %q", w.Code, body.Error.Code, tt.status, tt.code)
			}
		})
	}
}
