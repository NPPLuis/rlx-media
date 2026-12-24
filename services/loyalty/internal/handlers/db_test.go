package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/services"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/storage"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

const testSecret = "test-secret-0123456789abcdef0123456789"

type api struct {
	t       *testing.T
	router  *gin.Engine
	sync    *services.BrandSync
	wallets *services.WalletService
	google  *fakeGoogle
}

func newAPI(t *testing.T) *api { return newAPIWith(t, false) }

// newAPIWith makes an API with or without wallets that take everything.
func newAPIWith(t *testing.T, withWallets bool) *api {
	t.Helper()
	gin.SetMode(gin.TestMode)
	store := repositories.NewStore(databasetest.Open(t))
	files, err := storage.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	addresses, cardTokens := services.NewAddresses("https://cards.example.com"), services.NewCardTokens("card-secret-0123456789abcdef0123456789")
	google := &fakeGoogle{}
	var connected services.Wallets
	if withWallets {
		connected = services.Wallets{Google: google, Apple: fakeApple{}}
	}
	queue := connected.Queue()
	pictures := services.NewPictureService(store, files, queue)
	wallets := services.NewWalletService(store, cardTokens, addresses, pictures, connected)
	h := New(services.NewProgramService(store, queue), pictures, services.NewCardService(store, cardTokens, queue), wallets,
		services.NewTeamService(store, addresses), services.NewTokenVerifier(testSecret), addresses)
	return &api{t: t, router: h.Router(), sync: services.NewBrandSync(store, queue), wallets: wallets, google: google}
}

// claims are those of an access token as the auth service makes them.
func claims(userID uuid.UUID, role string) services.Claims {
	return services.Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{
		Subject:   userID.String(),
		Issuer:    "rlxmedia-auth",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}}
}

func sign(t *testing.T, method jwt.SigningMethod, secret any, c services.Claims) string {
	t.Helper()
	raw, err := jwt.NewWithClaims(method, c).SignedString(secret)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func token(t *testing.T, userID uuid.UUID) string {
	return sign(t, jwt.SigningMethodHS256, []byte(testSecret), claims(userID, "member"))
}

func (a *api) event(eventType string, data any) {
	a.t.Helper()
	raw, _ := json.Marshal(data)
	if err := a.sync.HandleBrandEvent(context.Background(), events.Incoming{ID: uuid.New(), Type: eventType, Data: raw}); err != nil {
		a.t.Fatal(err)
	}
}

// brand is a brand with an owner, an editor and a viewer.
func (a *api) brand(name string) (id string, owner, editor, viewer string) {
	a.t.Helper()
	brand, o, e, v := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	a.event(events.TypeBrandCreated, events.BrandData{BrandID: brand, Name: name, OwnerID: o, UpdatedAt: time.Now()})
	a.event(events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: brand, UserID: e, Role: "editor"})
	a.event(events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: brand, UserID: v, Role: "viewer"})
	return brand.String(), token(a.t, o), token(a.t, e), token(a.t, v)
}

type object = map[string]any

// do sends a request. headers are pairs of names and values.
func (a *api) do(method, path, bearer, body string, headers ...string) (int, object) {
	a.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	a.router.ServeHTTP(rec, req)
	var out object
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			a.t.Fatalf("%s %s: body %q is not JSON", method, path, rec.Body.String())
		}
	}
	return rec.Code, out
}

func errorCode(body object) string {
	e, _ := body["error"].(object)
	code, _ := e["code"].(string)
	return code
}

func (a *api) refused(status int, code, method, path, bearer, body string, headers ...string) {
	a.t.Helper()
	if got, out := a.do(method, path, bearer, body, headers...); got != status || errorCode(out) != code {
		a.t.Errorf("%s %s: %d %v, want %d %s", method, path, got, out, status, code)
	}
}

func key() []string { return []string{idempotencyHeader, uuid.NewString()} }

// customer gets a card and returns its code and token.
func (a *api) customer(slug, name string) (code, cardToken string) {
	a.t.Helper()
	status, body := a.do("POST", "/public/programs/"+slug+"/cards", "", `{"first_name":"`+name+`","accepted_terms":true}`)
	if status != http.StatusCreated {
		a.t.Fatalf("join: %d %v", status, body)
	}
	return body["card"].(object)["code"].(string), body["token"].(string)
}

func TestLoyaltyOverHTTP(t *testing.T) {
	a := newAPI(t)
	brand, owner, editor, viewer := a.brand("Northwind Coffee")
	program := "/brands/" + brand + "/program"

	a.refused(http.StatusNotFound, "program_not_found", "GET", program, viewer, "")
	a.refused(http.StatusForbidden, "forbidden", "PUT", program, viewer, programBody(""))
	a.refused(http.StatusUnprocessableEntity, "validation_failed", "PUT", program, owner, programBody(`,"stamps_required":20`))
	a.refused(http.StatusBadRequest, "invalid_body", "PUT", program, owner, programBody(`,"glow":true`))
	a.refused(http.StatusBadRequest, "invalid_body", "PUT", program, owner, `{`)
	a.refused(http.StatusRequestEntityTooLarge, "body_too_large", "PUT", program, owner, programBody(`,"name":"`+strings.Repeat("a", maxBodyBytes)+`"`))

	status, p := a.do("PUT", program, owner, programBody(`,"status":"draft"`))
	if status != http.StatusCreated || p["version"] != 1.0 || p["slug"] != "northwind-coffee" || p["daily_limit"] != 1.0 || p["display_name"] != nil {
		t.Fatalf("create: %d %v", status, p)
	}
	if style := p["style"].(object); style["stamp"] != "#f2c14e" || style["empty_slot"] != "outline" {
		t.Fatalf("style = %v", style)
	}
	a.refused(http.StatusNotFound, "program_not_found", "GET", "/public/programs/northwind-coffee", "", "")
	a.refused(http.StatusConflict, "version_conflict", "PUT", program, editor, programBody(""))
	status, p = a.do("PUT", program, editor, programBody(`,"version":1,"stamps_required":3,"daily_limit":null`))
	if status != http.StatusOK || p["version"] != 2.0 || p["status"] != "active" || p["daily_limit"] != nil {
		t.Fatalf("activate: %d %v", status, p)
	}
	status, out := a.do("PUT", program, owner, programBody(`,"version":2,"status":"draft"`))
	if fields, _ := out["error"].(object)["fields"].(object); status != http.StatusUnprocessableEntity || fields["status"] != "cannot go back to draft" {
		t.Fatalf("back to draft: %d %v", status, out)
	}
	if status, got := a.do("GET", program, viewer, ""); status != http.StatusOK || got["version"] != 2.0 {
		t.Fatalf("viewer reads: %d %v", status, got)
	}

	// The customer.
	status, public := a.do("GET", "/public/programs/northwind-coffee", "", "")
	if status != http.StatusOK || public["brand_name"] != "Northwind Coffee" || public["reward"] != "O cafea gratuită" || public["stamps_required"] != 3.0 {
		t.Fatalf("public program: %d %v", status, public)
	}
	for _, private := range []string{"id", "brand_id", "created_by", "version"} {
		if _, ok := public[private]; ok {
			t.Errorf("customers see %s", private)
		}
	}
	join := "/public/programs/northwind-coffee/cards"
	a.refused(http.StatusUnprocessableEntity, "validation_failed", "POST", join, "", `{"first_name":"Maria"}`)
	status, joined := a.do("POST", join, "", `{"first_name":" Maria ","accepted_terms":true}`)
	if status != http.StatusCreated {
		t.Fatalf("join: %d %v", status, joined)
	}
	mine := joined["card"].(object)
	code, cardToken := mine["code"].(string), joined["token"].(string)
	if mine["first_name"] != "Maria" || mine["stamps"] != 0.0 || mine["stamps_required"] != 3.0 || len(mine["rewards"].([]any)) != 0 {
		t.Fatalf("card = %v", mine)
	}

	// The member who scans it.
	card := "/brands/" + brand + "/cards/" + code
	a.refused(http.StatusForbidden, "forbidden", "GET", card, viewer, "")
	a.refused(http.StatusForbidden, "forbidden", "POST", card+"/stamps", viewer, `{"count":1}`, key()...)
	a.refused(http.StatusBadRequest, "invalid_idempotency_key", "POST", card+"/stamps", editor, `{"count":1}`)
	a.refused(http.StatusBadRequest, "invalid_idempotency_key", "POST", card+"/claims", editor, "", idempotencyHeader, "1")
	a.refused(http.StatusUnprocessableEntity, "validation_failed", "POST", card+"/stamps", editor, `{"count":11}`, key()...)
	a.refused(http.StatusConflict, "no_reward", "POST", card+"/claims", editor, "", key()...)
	k := key()
	status, stamped := a.do("POST", card+"/stamps", editor, `{"count":7}`, k...)
	if status != http.StatusCreated {
		t.Fatalf("stamp: %d %v", status, stamped)
	}
	event, now := stamped["event"].(object), stamped["card"].(object)
	if event["type"] != "stamp" || event["count"] != 7.0 || event["undone_at"] != nil || len(event["rewards"].([]any)) != 2 ||
		now["stamps"] != 1.0 || now["unused_rewards"] != 2.0 || now["remaining_today"] != nil || now["visits"] != 1.0 {
		t.Fatalf("stamped = %v", stamped)
	}
	if status, again := a.do("POST", card+"/stamps", editor, `{"count":7}`, k...); status != http.StatusCreated || again["event"].(object)["id"] != event["id"] {
		t.Fatalf("repeat: %d %v", status, again)
	}
	a.refused(http.StatusConflict, "idempotency_conflict", "POST", card+"/stamps", editor, `{"count":2}`, k...)

	a.refused(http.StatusNotFound, "reward_not_found", "POST", card+"/claims", editor, `{"reward_id":"`+uuid.NewString()+`"}`, key()...)
	a.refused(http.StatusBadRequest, "invalid_body", "POST", card+"/claims", editor, `{"reward_id":"first"}`, key()...)
	newest := now["rewards"].([]any)[1].(object)["id"].(string)
	status, given := a.do("POST", card+"/claims", editor, `{"reward_id":"`+newest+`"}`, key()...)
	if status != http.StatusCreated || given["event"].(object)["rewards"].([]any)[0].(object)["id"] != newest {
		t.Fatalf("claim: %d %v", status, given)
	}
	undo := func(event any) string { return "/brands/" + brand + "/card-events/" + event.(string) + "/undo" }
	a.refused(http.StatusConflict, "not_latest", "POST", undo(event["id"]), editor, "")
	status, undone := a.do("POST", undo(given["event"].(object)["id"]), owner, "")
	if status != http.StatusOK || undone["event"].(object)["undone_at"] == nil || undone["card"].(object)["unused_rewards"] != 2.0 {
		t.Fatalf("undo: %d %v", status, undone)
	}
	a.refused(http.StatusConflict, "already_undone", "POST", undo(given["event"].(object)["id"]), owner, "")
	a.refused(http.StatusNotFound, "event_not_found", "POST", undo(uuid.NewString()), owner, "")
	a.refused(http.StatusNotFound, "event_not_found", "POST", undo("x"), owner, "")

	// A code is found the way people write it.
	spelled := strings.ToLower(code[:4] + "-" + code[4:])
	status, details := a.do("GET", "/brands/"+brand+"/cards/"+spelled, editor, "")
	if status != http.StatusOK || details["code"] != code || len(details["events"].([]any)) != 2 {
		t.Fatalf("card: %d %v", status, details)
	}
	a.refused(http.StatusNotFound, "card_not_found", "GET", "/brands/"+brand+"/cards/K7P4QX2M", editor, "")

	status, stats := a.do("GET", "/brands/"+brand+"/loyalty-stats", viewer, "")
	if status != http.StatusOK || stats["cards"] != 1.0 || stats["cards_in_round"] != 1.0 || stats["stamps"] != 7.0 || stats["rewards_earned"] != 2.0 || stats["rewards_claimed"] != 0.0 {
		t.Fatalf("stats: %d %v", status, stats)
	}
	list := "/brands/" + brand + "/cards"
	a.refused(http.StatusForbidden, "forbidden", "GET", list, viewer, "")
	status, page := a.do("GET", list+"?q=mar&sort=-visits&per_page=5", owner, "")
	if status != http.StatusOK || len(page["data"].([]any)) != 1 || page["meta"].(object)["total"] != 1.0 || page["meta"].(object)["per_page"] != 5.0 {
		t.Fatalf("list: %d %v", status, page)
	}
	for _, query := range []string{"sort=code", "sort=stamps%3Bdrop", "page=0", "per_page=101", "q=%00", "q=%ff", "q=" + strings.Repeat("a", 101)} {
		a.refused(http.StatusBadRequest, "invalid_query", "GET", list+"?"+query, owner, "")
	}

	// The customer again.
	status, mine = a.do("GET", "/public/cards/"+cardToken, "", "")
	if status != http.StatusOK || mine["stamps"] != 1.0 || len(mine["rewards"].([]any)) != 2 || mine["program"].(object)["brand_name"] != "Northwind Coffee" {
		t.Fatalf("customer card: %d %v", status, mine)
	}
	if _, ok := mine["events"]; ok {
		t.Error("the customer sees who stamped the card")
	}
	a.refused(http.StatusNotFound, "card_not_found", "GET", "/public/cards/"+cardToken[:len(cardToken)-2]+"xx", "", "")
	a.refused(http.StatusNotFound, "card_not_found", "DELETE", "/public/cards/x", "", "")
	if status, body := a.do("DELETE", "/public/cards/"+cardToken, "", ""); status != http.StatusNoContent || body != nil {
		t.Fatalf("delete own card: %d %v", status, body)
	}
	a.refused(http.StatusNotFound, "card_not_found", "GET", "/public/cards/"+cardToken, "", "")
	a.refused(http.StatusNotFound, "card_not_found", "GET", card, editor, "")

	code, _ = a.customer("northwind-coffee", "Ioana")
	if status, _ := a.do("DELETE", list+"/"+code, editor, ""); status != http.StatusNoContent {
		t.Fatalf("delete a card: %d", status)
	}

	// Pausing.
	if status, _ := a.do("PUT", program, owner, programBody(`,"version":2,"status":"paused","stamps_required":3`)); status != http.StatusOK {
		t.Fatalf("pause: %d", status)
	}
	a.refused(http.StatusConflict, "program_not_active", "POST", join, "", `{"first_name":"Radu","accepted_terms":true}`)

	// Deleting the program, and making another.
	a.refused(http.StatusForbidden, "forbidden", "DELETE", program+"?version=3", editor, "")
	a.refused(http.StatusBadRequest, "invalid_query", "DELETE", program, owner, "")
	a.refused(http.StatusConflict, "version_conflict", "DELETE", program+"?version=2", owner, "")
	if status, body := a.do("DELETE", program+"?version=3", owner, ""); status != http.StatusNoContent || body != nil {
		t.Fatalf("delete the program: %d %v", status, body)
	}
	a.refused(http.StatusNotFound, "program_not_found", "GET", program, owner, "")
	a.refused(http.StatusNotFound, "program_not_found", "DELETE", program+"?version=3", owner, "")
	if status, p := a.do("PUT", program, editor, programBody("")); status != http.StatusCreated || p["version"] != 1.0 {
		t.Fatalf("make another: %d %v", status, p)
	}
}

func TestRefusedAddresses(t *testing.T) {
	a := newAPI(t)
	brand, owner, _, _ := a.brand("Northwind Coffee")
	a.refused(http.StatusNotFound, "brand_not_found", "GET", "/brands/x/program", owner, "")
	a.refused(http.StatusNotFound, "brand_not_found", "GET", "/brands/"+uuid.NewString()+"/program", owner, "")
	a.refused(http.StatusNotFound, "not_found", "GET", "/brands/"+brand, owner, "")
	for _, slug := range []string{"no-such-program", "Northwind", "%00", "%ff", strings.Repeat("a", 61)} {
		a.refused(http.StatusNotFound, "program_not_found", "GET", "/public/programs/"+slug, "", "")
	}
	if status, body := a.do("GET", "/healthz", "", ""); status != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("health: %d %v", status, body)
	}
}

func TestTokens(t *testing.T) {
	a := newAPI(t)
	brand, _, _, _ := a.brand("Northwind Coffee")
	user := uuid.New()
	secret := []byte(testSecret)
	expired, foreign, unnamed := claims(user, "member"), claims(user, "member"), claims(user, "member")
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
	foreign.Issuer = "someone-else"
	unnamed.Subject = "admin"
	eternal := claims(user, "admin")
	eternal.ExpiresAt = nil

	for _, route := range [][2]string{
		{"GET", "/program"}, {"PUT", "/program"}, {"GET", "/loyalty-stats"}, {"GET", "/cards"}, {"GET", "/cards/K7P4QX2M"}, {"DELETE", "/cards/K7P4QX2M"},
		{"POST", "/cards/K7P4QX2M/stamps"}, {"POST", "/cards/K7P4QX2M/claims"}, {"POST", "/card-events/" + uuid.NewString() + "/undo"},
	} {
		a.refused(http.StatusUnauthorized, "unauthenticated", route[0], "/brands/"+brand+route[1], "", "")
		for name, bearer := range map[string]string{
			"nonsense":        "x",
			"expired":         sign(t, jwt.SigningMethodHS256, secret, expired),
			"other issuer":    sign(t, jwt.SigningMethodHS256, secret, foreign),
			"no user":         sign(t, jwt.SigningMethodHS256, secret, unnamed),
			"no expiry":       sign(t, jwt.SigningMethodHS256, secret, eternal),
			"other secret":    sign(t, jwt.SigningMethodHS256, []byte("other-secret-0123456789abcdef012345678"), claims(user, "admin")),
			"other algorithm": sign(t, jwt.SigningMethodHS512, secret, claims(user, "admin")),
			"no signature":    sign(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, claims(user, "admin")),
		} {
			if status, body := a.do(route[0], "/brands/"+brand+route[1], bearer, ""); status != http.StatusUnauthorized || errorCode(body) != "invalid_token" {
				t.Errorf("%s with a token with %s: %d %v", route, name, status, body)
			}
		}
	}

	// An administrator acts as the owner of a brand that exists.
	admin := sign(t, jwt.SigningMethodHS256, secret, claims(user, "admin"))
	if status, body := a.do("PUT", "/brands/"+brand+"/program", admin, programBody("")); status != http.StatusCreated {
		t.Fatalf("admin: %d %v", status, body)
	}
}

func TestNewCardLimitOverHTTP(t *testing.T) {
	a := newAPI(t)
	brand, owner, _, _ := a.brand("Northwind Coffee")
	if status, body := a.do("PUT", "/brands/"+brand+"/program", owner, programBody("")); status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	join := func(headers ...string) (int, object) {
		return a.do("POST", "/public/programs/northwind-coffee/cards", "", `{"first_name":"Maria","accepted_terms":true}`, headers...)
	}
	for i := range 30 {
		if status, body := join(clientIPHeader, "203.0.113.7"); status != http.StatusCreated {
			t.Fatalf("card %d: %d %v", i+1, status, body)
		}
	}
	if status, body := join(clientIPHeader, "203.0.113.7"); status != http.StatusTooManyRequests || errorCode(body) != "too_many_cards" {
		t.Fatalf("card 31: %d %v", status, body)
	}
	// The usual proxy headers come from the visitor and change nothing.
	if status, _ := join(clientIPHeader, "203.0.113.7", "X-Forwarded-For", "198.51.100.1", "X-Real-IP", "198.51.100.1"); status != http.StatusTooManyRequests {
		t.Fatalf("a visitor chose their own address: %d", status)
	}
	if status, _ := join(clientIPHeader, "203.0.113.8"); status != http.StatusCreated {
		t.Fatal("another phone was refused")
	}
	for _, header := range []string{"", "nonsense"} {
		if status, _ := join(clientIPHeader, header); status != http.StatusCreated {
			t.Fatalf("address %q: %d", header, status)
		}
	}
}

// Neither the token of a card nor a name may reach the logs: the first opens
// the card and the second is personal.
func TestLogsStayPrivate(t *testing.T) {
	a := newAPI(t)
	brand, owner, _, _ := a.brand("Northwind Coffee")
	if status, body := a.do("PUT", "/brands/"+brand+"/program", owner, programBody("")); status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	a.router.GET("/public/panics/:token", func(*gin.Context) { panic("broken") })
	a.router.GET("/public/breaks/:token", func(*gin.Context) { panic(http.ErrAbortHandler) })

	var logs bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(before)
	gin.DefaultErrorWriter = &logs
	defer func() { gin.DefaultErrorWriter = os.Stderr }()

	_, cardToken := a.customer("northwind-coffee", "Brunhilda")
	for _, request := range []struct {
		method, path string
		status       int
	}{
		{"GET", "/public/cards/" + cardToken, http.StatusOK},
		{"GET", "/public/panics/" + cardToken, http.StatusInternalServerError},
		// The connection broke, so there is nobody to answer.
		{"GET", "/public/breaks/" + cardToken, http.StatusOK},
		{"GET", "/elsewhere/" + cardToken, http.StatusNotFound},
		{"GET", "/brands/" + brand + "/cards?q=Brunhilda", http.StatusOK},
		{"DELETE", "/public/cards/" + cardToken, http.StatusNoContent},
	} {
		if status, body := a.do(request.method, request.path, owner, ""); status != request.status {
			t.Fatalf("%s %s: %d %v", request.method, request.path, status, body)
		}
	}
	out := logs.String()
	for _, secret := range []string{cardToken, "Brunhilda", owner} {
		if strings.Contains(out, secret) {
			t.Errorf("the logs hold %q:\n%s", secret, out)
		}
	}
	for _, want := range []string{"route=/public/cards/:token status=200", "route=/brands/:brandId/cards status=200", `msg="request panicked"`} {
		if !strings.Contains(out, want) {
			t.Errorf("the logs do not hold %q:\n%s", want, out)
		}
	}
}
