package handlers

import (
	"net/http"
	"testing"
)

func TestFollowRoutes(t *testing.T) {
	s := newTestServer(t)
	anaToken, anaID := s.session("/auth/register", map[string]string{"email": "ana@example.com", "password": "correct-horse", "name": "Ana"}, http.StatusCreated)
	bobToken, bobID := s.session("/auth/register", map[string]string{"email": "bob@example.com", "password": "correct-horse", "name": "Bob"}, http.StatusCreated)
	if code, out := s.do(http.MethodPatch, "/users/me", anaToken, map[string]any{"bio": "Films and photos.", "is_private": true}); code != http.StatusOK {
		t.Fatalf("make Ana private = %d %v", code, out)
	}

	cases := []struct {
		name, method, path, token string
		want                      int
		check                     func(out map[string]any) bool
	}{
		{"visitor cannot follow", http.MethodPut, "/users/" + anaID + "/follow", "", http.StatusUnauthorized, nil},
		{"nobody follows themselves", http.MethodPut, "/users/" + bobID + "/follow", bobToken, http.StatusUnprocessableEntity, nil},
		{"malformed id", http.MethodPut, "/users/nope/follow", bobToken, http.StatusNotFound, nil},
		{"visitor cannot list a private profile's followers", http.MethodGet, "/users/" + anaID + "/followers", "", http.StatusForbidden, nil},
		{"Bob asks to follow Ana", http.MethodPut, "/users/" + anaID + "/follow", bobToken, http.StatusOK,
			func(out map[string]any) bool { return out["status"] == "pending" }},
		{"Bob sees a pending request and no bio", http.MethodGet, "/users/" + anaID, bobToken, http.StatusOK,
			func(out map[string]any) bool { _, bio := out["bio"]; return out["follow_status"] == "pending" && !bio }},
		{"a pending follower cannot list", http.MethodGet, "/users/" + anaID + "/following", bobToken, http.StatusForbidden, nil},
		{"Ana sees the request", http.MethodGet, "/users/me/follow-requests", anaToken, http.StatusOK,
			func(out map[string]any) bool {
				data := out["data"].([]any)
				return len(data) == 1 && data[0].(map[string]any)["id"] == bobID
			}},
		{"bad sort", http.MethodGet, "/users/me/follow-requests?sort=email", anaToken, http.StatusBadRequest, nil},
		{"Bob cannot accept his own request", http.MethodPost, "/users/me/follow-requests/" + anaID + "/accept", bobToken, http.StatusNotFound, nil},
		{"Ana accepts", http.MethodPost, "/users/me/follow-requests/" + bobID + "/accept", anaToken, http.StatusOK,
			func(out map[string]any) bool { return out["status"] == "accepted" && out["accepted_at"] != nil }},
		{"Bob now sees the bio and the counts", http.MethodGet, "/users/" + anaID, bobToken, http.StatusOK,
			func(out map[string]any) bool {
				_, email := out["email"]
				return out["bio"] == "Films and photos." && out["follow_status"] == "accepted" && out["followers_count"] == 1.0 && !email
			}},
		{"Bob lists Ana's followers", http.MethodGet, "/users/" + anaID + "/followers", bobToken, http.StatusOK,
			func(out map[string]any) bool {
				return out["meta"].(map[string]any)["total"] == 1.0 && out["data"].([]any)[0].(map[string]any)["since"] != nil
			}},
		{"Ana sees her own counts and email", http.MethodGet, "/users/" + anaID, anaToken, http.StatusOK,
			func(out map[string]any) bool {
				_, st := out["follow_status"]
				return out["email"] == "ana@example.com" && out["followers_count"] == 1.0 && !st
			}},
		{"Ana removes Bob", http.MethodDelete, "/users/me/followers/" + bobID, anaToken, http.StatusNoContent, nil},
		{"removing again is not found", http.MethodDelete, "/users/me/followers/" + bobID, anaToken, http.StatusNotFound, nil},
		{"Ana follows public Bob at once", http.MethodPut, "/users/" + bobID + "/follow", anaToken, http.StatusOK,
			func(out map[string]any) bool { return out["status"] == "accepted" }},
		{"a visitor lists Bob's followers", http.MethodGet, "/users/" + bobID + "/followers?sort=name&per_page=5", "", http.StatusOK,
			func(out map[string]any) bool { return out["meta"].(map[string]any)["total"] == 1.0 }},
		{"Ana unfollows", http.MethodDelete, "/users/" + bobID + "/follow", anaToken, http.StatusNoContent, nil},
		{"unfollowing again is fine", http.MethodDelete, "/users/" + bobID + "/follow", anaToken, http.StatusNoContent, nil},
		{"declining a missing request", http.MethodDelete, "/users/me/follow-requests/" + bobID, anaToken, http.StatusNotFound, nil},
	}
	// The cases run in order: later ones depend on earlier changes.
	for _, tc := range cases {
		code, out := s.do(tc.method, tc.path, tc.token, nil)
		if code != tc.want {
			t.Errorf("%s: %s %s = %d %v, want %d", tc.name, tc.method, tc.path, code, out, tc.want)
			continue
		}
		if code >= 400 {
			if _, ok := out["error"].(map[string]any); !ok {
				t.Errorf("%s: error body has the wrong shape: %v", tc.name, out)
			}
		}
		if tc.check != nil && !tc.check(out) {
			t.Errorf("%s: unexpected body %v", tc.name, out)
		}
	}
}
