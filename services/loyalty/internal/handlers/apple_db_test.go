package handlers

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/apple"
)

// fakeApple is an Apple Wallet whose passes are only the serial number and the
// token of the card.
type fakeApple struct{}

func (fakeApple) PassType() string   { return "pass.com.example.cards" }
func (fakeApple) Expires() time.Time { return time.Date(2027, 11, 4, 0, 0, 0, 0, time.UTC) }
func (fakeApple) Pass(card apple.Card) ([]byte, error) {
	return []byte(card.Serial + " " + card.Token), nil
}
func (fakeApple) Push(context.Context, string) error { return nil }

func TestAppleWalletOverHTTP(t *testing.T) {
	a := newAPIWith(t, true)
	brand, owner, editor, viewer := a.brand("Northwind Coffee")
	if status, body := a.do("PUT", "/brands/"+brand+"/program", owner, programBody("")); status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	code, card := a.customer("northwind-coffee", "Maria")
	rec := a.file("GET", "/public/cards/"+card+"/apple", "", "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/vnd.apple.pkpass" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("pass: %d %v", rec.Code, rec.Header())
	}
	serial, secret, _ := strings.Cut(rec.Body.String(), " ")
	a.refused(http.StatusNotFound, "card_not_found", "GET", "/public/cards/nonsense/apple", "", "")

	const v1 = "/apple/v1"
	registration := v1 + "/devices/device-1/registrations/pass.com.example.cards"
	auth := []string{"Authorization", "ApplePass " + secret}
	call := func(method, path, body string, headers ...string) (int, string, http.Header) {
		t.Helper()
		rec := a.file(method, path, "", body, headers...)
		return rec.Code, rec.Body.String(), rec.Header()
	}
	expect := func(status int, method, path, body string, headers ...string) {
		t.Helper()
		if got, out, _ := call(method, path, body, headers...); got != status {
			t.Errorf("%s %s: %d %s, want %d", method, path, got, out, status)
		}
	}
	push := `{"pushToken":"0a1b2c"}`
	expect(http.StatusUnauthorized, "POST", registration+"/"+serial, push)
	expect(http.StatusUnauthorized, "POST", registration+"/"+serial, push, "Authorization", "Bearer "+secret)
	expect(http.StatusBadRequest, "POST", registration+"/"+serial, `{}`, auth...)
	expect(http.StatusBadRequest, "POST", registration+"/"+serial, `{"pushToken":"../../x"}`, auth...)
	expect(http.StatusNoContent, "GET", registration, "")
	expect(http.StatusCreated, "POST", registration+"/"+serial, push, auth...)
	expect(http.StatusOK, "POST", registration+"/"+serial, push, auth...)

	status, list := a.do("GET", registration, "", "")
	if serials, _ := list["serialNumbers"].([]any); status != http.StatusOK || len(serials) != 1 || serials[0] != serial {
		t.Fatalf("changed: %d %v", status, list)
	}
	tag := list["lastUpdated"].(string)
	expect(http.StatusNoContent, "GET", registration+"?passesUpdatedSince="+tag, "")
	if status, body := a.do("POST", "/brands/"+brand+"/cards/"+code+"/stamps", editor, `{"count":1}`, key()...); status != http.StatusCreated {
		t.Fatalf("stamp: %d %v", status, body)
	}
	expect(http.StatusOK, "GET", registration+"?passesUpdatedSince="+tag, "")

	pass := v1 + "/passes/pass.com.example.cards/" + serial
	expect(http.StatusUnauthorized, "GET", pass, "")
	time.Sleep(time.Until(time.Now().Truncate(time.Second).Add(time.Second)))
	status, _, header := call("GET", pass, "", auth...)
	if status != http.StatusOK || header.Get("Content-Type") != "application/vnd.apple.pkpass" || header.Get("Last-Modified") == "" {
		t.Fatalf("updated pass: %d %v", status, header)
	}
	expect(http.StatusNotModified, "GET", pass, "", append([]string{"If-Modified-Since", header.Get("Last-Modified")}, auth...)...)

	expect(http.StatusUnauthorized, "DELETE", registration+"/"+serial, "")
	expect(http.StatusOK, "DELETE", registration+"/"+serial, "", auth...)
	expect(http.StatusNoContent, "GET", registration, "")
	expect(http.StatusOK, "POST", v1+"/log", `{"logs":["something"]}`)
	expect(http.StatusOK, "POST", v1+"/log", `nonsense`)

	status, wallets := a.do("GET", "/brands/"+brand+"/wallets", viewer, "")
	if w, _ := wallets["apple"].(object); status != http.StatusOK || w["configured"] != true || w["expires_at"] != "2027-11-04T00:00:00Z" {
		t.Fatalf("wallets: %d %v", status, wallets)
	}
}

func TestAppleWithoutKeys(t *testing.T) {
	a := newAPI(t)
	for _, path := range []string{"/passes/pass.com.example.cards/" + uuid.NewString(), "/devices/d/registrations/pass.com.example.cards"} {
		a.refused(http.StatusServiceUnavailable, "not_configured", "GET", "/apple/v1"+path, "", "")
	}
}
