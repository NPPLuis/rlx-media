package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/services"
)

// These tests drive the router against a real PostgreSQL database and are
// skipped unless TEST_DATABASE_URL is set (see databasetest).

const testSecret = "0123456789abcdef0123456789abcdef"

type testServer struct {
	t      *testing.T
	router http.Handler
}

func newTestServer(t *testing.T) *testServer {
	t.Helper()
	gin.SetMode(gin.TestMode)
	store := repositories.NewStore(databasetest.Open(t))
	tokens := services.NewTokenService(testSecret, 15*time.Minute)
	auth := services.NewAuthService(store, tokens, time.Hour)
	if _, err := auth.EnsureAdmin(context.Background(), "admin@example.com", "admin-password"); err != nil {
		t.Fatal(err)
	}
	return &testServer{t: t, router: New(auth, services.NewUserService(store), services.NewFollowService(store), tokens).Router()}
}

func (s *testServer) do(method, path, token string, body any) (int, map[string]any) {
	s.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			s.t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			s.t.Fatalf("%s %s: invalid JSON %q", method, path, rec.Body.String())
		}
	}
	return rec.Code, out
}

// session signs in and returns the access token and user ID.
func (s *testServer) session(path string, body map[string]string, want int) (token, id string) {
	s.t.Helper()
	code, out := s.do(http.MethodPost, path, "", body)
	if code != want {
		s.t.Fatalf("POST %s = %d %v, want %d", path, code, out, want)
	}
	user := out["user"].(map[string]any)
	return out["access_token"].(string), user["id"].(string)
}

func TestProfileVisibility(t *testing.T) {
	s := newTestServer(t)
	adminToken, _ := s.session("/auth/login", map[string]string{"email": "admin@example.com", "password": "admin-password"}, http.StatusOK)
	anaToken, anaID := s.session("/auth/register", map[string]string{"email": "ana@example.com", "password": "correct-horse", "name": "Ana"}, http.StatusCreated)
	bobToken, bobID := s.session("/auth/register", map[string]string{"email": "bob@example.com", "password": "correct-horse", "name": "Bob"}, http.StatusCreated)

	if code, out := s.do(http.MethodPatch, "/users/me", anaToken, map[string]any{"bio": "Films and photos.", "is_private": true}); code != http.StatusOK {
		t.Fatalf("make Ana private = %d %v", code, out)
	}
	if code, out := s.do(http.MethodPatch, "/users/me", bobToken, map[string]any{"bio": "Sound design."}); code != http.StatusOK {
		t.Fatalf("set Bob's bio = %d %v", code, out)
	}

	cases := []struct {
		name, viewer, profile string
		wantBio, wantEmail    bool
	}{
		{"visitor sees only name and picture of a private profile", "", anaID, false, false},
		{"another member sees only name and picture of a private profile", bobToken, anaID, false, false},
		{"owner sees the whole private account", anaToken, anaID, true, true},
		{"admin sees the whole private account", adminToken, anaID, true, true},
		{"visitor sees the bio of a public profile but not the email", "", bobID, true, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, out := s.do(http.MethodGet, "/users/"+tc.profile, tc.viewer, nil)
			if code != http.StatusOK {
				t.Fatalf("status = %d %v", code, out)
			}
			if out["name"] == "" || out["id"] != tc.profile {
				t.Errorf("missing name or id: %v", out)
			}
			_, hasBio := out["bio"]
			_, hasEmail := out["email"]
			if hasBio != tc.wantBio || hasEmail != tc.wantEmail {
				t.Errorf("bio shown=%v email shown=%v, want %v %v: %v", hasBio, hasEmail, tc.wantBio, tc.wantEmail, out)
			}
			if _, ok := out["password_hash"]; ok {
				t.Error("profile leaks the password hash")
			}
		})
	}

	if code, _ := s.do(http.MethodGet, "/users/"+anaID, "not-a-token", nil); code != http.StatusUnauthorized {
		t.Errorf("an invalid token on a public route = %d, want 401", code)
	}
}

func TestAdminRoutes(t *testing.T) {
	s := newTestServer(t)
	adminToken, adminID := s.session("/auth/login", map[string]string{"email": "admin@example.com", "password": "admin-password"}, http.StatusOK)
	anaToken, anaID := s.session("/auth/register", map[string]string{"email": "ana@example.com", "password": "correct-horse", "name": "Ana"}, http.StatusCreated)

	cases := []struct {
		name, method, path, token string
		body                      any
		want                      int
	}{
		{"visitor cannot list", http.MethodGet, "/admin/users", "", nil, http.StatusUnauthorized},
		{"member cannot list", http.MethodGet, "/admin/users", anaToken, nil, http.StatusForbidden},
		{"member cannot change roles", http.MethodPatch, "/admin/users/" + anaID + "/role", anaToken, map[string]string{"role": "admin"}, http.StatusForbidden},
		{"admin lists", http.MethodGet, "/admin/users?q=ana&sort=name", adminToken, nil, http.StatusOK},
		{"sort outside the whitelist", http.MethodGet, "/admin/users?sort=password_hash", adminToken, nil, http.StatusBadRequest},
		{"per_page above the limit", http.MethodGet, "/admin/users?per_page=101", adminToken, nil, http.StatusBadRequest},
		{"unknown role value", http.MethodPatch, "/admin/users/" + anaID + "/role", adminToken, map[string]string{"role": "owner"}, http.StatusUnprocessableEntity},
		{"last admin cannot demote itself", http.MethodPatch, "/admin/users/" + adminID + "/role", adminToken, map[string]string{"role": "member"}, http.StatusConflict},
		{"last admin cannot be deleted", http.MethodDelete, "/admin/users/" + adminID, adminToken, nil, http.StatusConflict},
		{"admin promotes a member", http.MethodPatch, "/admin/users/" + anaID + "/role", adminToken, map[string]string{"role": "admin"}, http.StatusOK},
		{"admin deletes the other admin", http.MethodDelete, "/admin/users/" + anaID, adminToken, nil, http.StatusNoContent},
		{"deleted account is gone", http.MethodGet, "/admin/users/" + anaID, adminToken, nil, http.StatusNotFound},
		{"malformed id", http.MethodGet, "/admin/users/not-a-uuid", adminToken, nil, http.StatusNotFound},
	}
	// The cases run in order: later ones depend on earlier changes.
	for _, tc := range cases {
		code, out := s.do(tc.method, tc.path, tc.token, tc.body)
		if code != tc.want {
			t.Errorf("%s: %s %s = %d %v, want %d", tc.name, tc.method, tc.path, code, out, tc.want)
		}
		if code >= 400 {
			if _, ok := out["error"].(map[string]any); !ok {
				t.Errorf("%s: error body has the wrong shape: %v", tc.name, out)
			}
		}
	}

	code, out := s.do(http.MethodGet, "/admin/users?per_page=1", adminToken, nil)
	if code != http.StatusOK {
		t.Fatalf("list = %d", code)
	}
	meta := out["meta"].(map[string]any)
	if meta["total"].(float64) != 1 || meta["per_page"].(float64) != 1 || len(out["data"].([]any)) != 1 {
		t.Errorf("list after delete = %v", out)
	}
}
