package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/services"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

const testSecret = "test-secret-0123456789abcdef0123456789"

type api struct {
	t      *testing.T
	router http.Handler
	sync   *services.EventSync
}

func newAPI(t *testing.T) *api {
	t.Helper()
	store := repositories.NewStore(databasetest.Open(t))
	h := New(services.NewTemplateService(store), services.NewTokenVerifier(testSecret))
	return &api{t: t, router: h.Router(), sync: services.NewEventSync(store)}
}

func token(t *testing.T, userID uuid.UUID, role string, ttl time.Duration) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(jwt.SigningMethodHS256, services.Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    "rlxmedia-auth",
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
		},
	}).SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func (a *api) event(topic, eventType string, data any) {
	a.t.Helper()
	raw, _ := json.Marshal(data)
	if err := a.sync.HandleEvent(context.Background(), topic, events.Incoming{ID: uuid.New(), Type: eventType, Data: raw}); err != nil {
		a.t.Fatal(err)
	}
}

func (a *api) do(method, path, bearer, body string) (int, map[string]any) {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			a.t.Fatalf("%s %s: body %q is not JSON", method, path, rec.Body.String())
		}
	}
	return rec.Code, out
}

func errorCode(body map[string]any) string {
	e, _ := body["error"].(map[string]any)
	code, _ := e["code"].(string)
	return code
}

func TestGalleryOverHTTP(t *testing.T) {
	a := newAPI(t)
	sara, tom := uuid.New(), uuid.New()
	brand, design := uuid.New(), uuid.New()
	a.event(events.TopicUsers, events.TypeUserRegistered, events.UserData{ID: sara, Name: "Sara Lindqvist", UpdatedAt: time.Now()})
	a.event(events.TopicBrands, events.TypeBrandCreated, events.BrandData{BrandID: brand, Name: "Northwind Coffee", OwnerID: sara, UpdatedAt: time.Now()})
	a.event(events.TopicDesigns, events.TypeDesignCreated, events.DesignData{ID: design, BrandID: brand, CreatedBy: sara})
	saraToken, tomToken := token(t, sara, "member", time.Hour), token(t, tom, "member", time.Hour)

	publish := `{"design_id":"` + design.String() + `","title":"Autumn post","category":"post","tags":["Coffee"],"width":1080,"height":1080,"document":{"nodes":[]}}`
	if code, body := a.do("POST", "/templates", "", publish); code != http.StatusUnauthorized || errorCode(body) != "unauthenticated" {
		t.Fatalf("publish without a token: %d %v", code, body)
	}
	if code, body := a.do("POST", "/templates", saraToken, `{"title":""}`); code != http.StatusUnprocessableEntity || errorCode(body) != "validation_failed" {
		t.Fatalf("publish invalid: %d %v", code, body)
	}
	if code, body := a.do("POST", "/templates", tomToken, publish); code != http.StatusNotFound || errorCode(body) != "design_not_found" {
		t.Fatalf("publish by an outsider: %d %v", code, body)
	}
	code, body := a.do("POST", "/templates", saraToken, publish)
	if code != http.StatusCreated || body["design_id"] != design.String() || body["can_edit"] != true {
		t.Fatalf("publish: %d %v", code, body)
	}
	id := body["id"].(string)
	if code, body := a.do("POST", "/templates", saraToken, publish); code != http.StatusConflict || errorCode(body) != "already_published" {
		t.Fatalf("publish twice: %d %v", code, body)
	}

	// Visitors read the gallery; the source design is not shown to them.
	code, body = a.do("GET", "/templates/"+id, "", "")
	if code != http.StatusOK || body["design_id"] != nil || body["liked"] != false || body["document"] == nil {
		t.Fatalf("visitor get: %d %v", code, body)
	}
	if b := body["brand"].(map[string]any); b["name"] != "Northwind Coffee" {
		t.Fatalf("brand = %v", b)
	}
	code, body = a.do("GET", "/templates?tag=coffee&sort=-likes&category=post&type=design&brand="+brand.String(), "", "")
	if code != http.StatusOK || len(body["data"].([]any)) != 1 || body["meta"].(map[string]any)["total"] != float64(1) {
		t.Fatalf("visitor list: %d %v", code, body)
	}
	if _, ok := body["data"].([]any)[0].(map[string]any)["document"]; ok {
		t.Fatal("a listing carries the document")
	}
	for _, q := range []string{"sort=popular", "category=meme", "type=video", "brand=x", "author=1", "tag=a/b", "page=0", "per_page=101"} {
		if code, body := a.do("GET", "/templates?"+q, "", ""); code != http.StatusBadRequest || errorCode(body) != "invalid_query" {
			t.Fatalf("list ?%s: %d %v", q, code, body)
		}
	}
	if code, body := a.do("GET", "/templates", "not-a-token", ""); code != http.StatusUnauthorized || errorCode(body) != "invalid_token" {
		t.Fatalf("list with a bad token: %d %v", code, body)
	}
	if code, _ := a.do("GET", "/templates", token(t, tom, "member", -time.Minute), ""); code != http.StatusUnauthorized {
		t.Fatalf("list with an expired token: %d", code)
	}
	if code, body := a.do("GET", "/templates/nope", "", ""); code != http.StatusNotFound || errorCode(body) != "template_not_found" {
		t.Fatalf("get bad ID: %d %v", code, body)
	}

	// Likes need an account.
	if code, _ := a.do("PUT", "/templates/"+id+"/like", "", ""); code != http.StatusUnauthorized {
		t.Fatalf("visitor like: %d", code)
	}
	if code, body := a.do("PUT", "/templates/"+id+"/like", tomToken, ""); code != http.StatusOK || body["liked"] != true || body["likes_count"] != float64(1) {
		t.Fatalf("like: %d %v", code, body)
	}
	if code, body := a.do("GET", "/templates/"+id, tomToken, ""); code != http.StatusOK || body["liked"] != true || body["can_edit"] != false {
		t.Fatalf("get as liker: %d %v", code, body)
	}
	if code, body := a.do("DELETE", "/templates/"+id+"/like", tomToken, ""); code != http.StatusOK || body["liked"] != false || body["likes_count"] != float64(0) {
		t.Fatalf("unlike: %d %v", code, body)
	}

	if code, body := a.do("PATCH", "/templates/"+id, tomToken, `{"title":"Mine now"}`); code != http.StatusForbidden || errorCode(body) != "forbidden" {
		t.Fatalf("patch by a stranger: %d %v", code, body)
	}
	if code, body := a.do("PATCH", "/templates/"+id, saraToken, `{"document":{}}`); code != http.StatusUnprocessableEntity {
		t.Fatalf("patch document alone: %d %v", code, body)
	}
	if code, body := a.do("PATCH", "/templates/"+id, saraToken, `{"title":"Winter post","tags":["winter"]}`); code != http.StatusOK || body["title"] != "Winter post" {
		t.Fatalf("patch: %d %v", code, body)
	}
	if code, body := a.do("GET", "/designs/"+design.String()+"/template", saraToken, ""); code != http.StatusOK || body["id"] != id {
		t.Fatalf("design template: %d %v", code, body)
	}

	code, body = a.do("GET", "/categories", "", "")
	if code != http.StatusOK || len(body["data"].([]any)) != 6 {
		t.Fatalf("categories: %d %v", code, body)
	}
	code, body = a.do("GET", "/tags?q=Win", "", "")
	if code != http.StatusOK || len(body["data"].([]any)) != 1 {
		t.Fatalf("tags: %d %v", code, body)
	}
	if code, _ := a.do("GET", "/tags?sort=random", "", ""); code != http.StatusBadRequest {
		t.Fatalf("tags with a bad sort: %d", code)
	}

	if code, _ := a.do("DELETE", "/templates/"+id, saraToken, ""); code != http.StatusNoContent {
		t.Fatalf("delete: %d", code)
	}
	if code, _ := a.do("GET", "/templates/"+id, "", ""); code != http.StatusNotFound {
		t.Fatalf("get after delete: %d", code)
	}
}
