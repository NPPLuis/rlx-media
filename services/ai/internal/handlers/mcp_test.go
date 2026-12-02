package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/mcpclient"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/ai/internal/services"
)

type listedServers []mcpclient.Status

func (l listedServers) Tools() []models.Tool { return nil }
func (l listedServers) Call(context.Context, string, json.RawMessage) (string, bool) {
	return "", true
}
func (l listedServers) Servers() []mcpclient.Status { return l }

func TestListMCPServers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := strings.Repeat("s", 32)
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, services.Claims{Role: "member", RegisteredClaims: jwt.RegisteredClaims{
		Subject: uuid.NewString(), Issuer: "rlxmedia-auth", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	servers := listedServers{
		{Name: "docs", Connected: true, Skipped: 1, CheckedAt: &at, Tools: []mcpclient.Tool{{Name: "search", FullName: "mcp__docs__search", Description: "Search.", InputSchema: json.RawMessage(`{"type":"object"}`)}}},
		{Name: "stock", Error: "could not be reached", CheckedAt: &at},
		{Name: "crm", Error: "not checked yet"},
	}
	tests := []struct {
		name    string
		servers services.ToolServers
		query   string
		auth    bool
		status  int
		want    []string
		absent  []string
	}{
		{"no token", servers, "", false, http.StatusUnauthorized, nil, nil},
		{"first page", servers, "?per_page=2", true, http.StatusOK, []string{
			`"name":"docs","status":"connected","error":null,"tools":[{"name":"search","full_name":"mcp__docs__search","description":"Search."}],"skipped_tools":1,"checked_at":"2026-12-02T10:00:00Z"`,
			`"name":"stock","status":"unavailable","error":"could not be reached","tools":[]`,
			`"meta":{"page":1,"per_page":2,"total":3}`,
		}, []string{"crm", "input_schema", "url", "headers"}},
		{"second page", servers, "?per_page=2&page=2", true, http.StatusOK, []string{`"name":"crm"`, `"checked_at":null`, `"total":3`}, []string{"docs"}},
		{"past the end", servers, "?page=9", true, http.StatusOK, []string{`"data":[]`, `"total":3`}, nil},
		{"bad page", servers, "?page=0", true, http.StatusBadRequest, nil, nil},
		{"none configured", nil, "", true, http.StatusOK, []string{`"data":[]`, `"total":0`}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chats := services.NewAssistantService(context.Background(), nil, nil, "claude-opus-5-5", time.Minute, tt.servers)
			router := New(nil, chats, services.NewTokenVerifier(secret)).Router()
			req := httptest.NewRequest(http.MethodGet, "/mcp/servers"+tt.query, nil)
			if tt.auth {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tt.status {
				t.Fatalf("status = %d, want %d: %s", w.Code, tt.status, w.Body)
			}
			for _, s := range tt.want {
				if !strings.Contains(w.Body.String(), s) {
					t.Errorf("missing %s in %s", s, w.Body)
				}
			}
			for _, s := range tt.absent {
				if strings.Contains(w.Body.String(), s) {
					t.Errorf("unexpected %s in %s", s, w.Body)
				}
			}
		})
	}
}
