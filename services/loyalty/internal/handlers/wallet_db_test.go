package handlers

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/google"
)

// fakeGoogle is a Google Wallet that takes everything, unless err is set.
type fakeGoogle struct{ err error }

func (f *fakeGoogle) PutProgram(context.Context, google.Program) error { return f.err }
func (f *fakeGoogle) PutCard(context.Context, google.Card, bool) error { return f.err }
func (f *fakeGoogle) DeleteCard(context.Context, string, string) error { return f.err }
func (f *fakeGoogle) SaveURL(cardID, _ string) (string, error) {
	return "https://pay.example/" + cardID, nil
}

func TestGoogleWalletOverHTTP(t *testing.T) {
	a := newAPIWith(t, true)
	brand, owner, _, viewer := a.brand("Northwind Coffee")
	if status, body := a.do("PUT", "/brands/"+brand+"/program", owner, programBody("")); status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	if status, body := a.do("GET", "/capabilities", viewer, ""); status != http.StatusOK || body["wallets"].(object)["google"] != true {
		t.Fatalf("capabilities: %d %v", status, body)
	}
	a.refused(http.StatusUnauthorized, "unauthenticated", "GET", "/capabilities", "", "")
	if status, body := a.do("GET", "/public/programs/northwind-coffee", "", ""); status != http.StatusOK || body["wallets"].(object)["google"] != true {
		t.Fatalf("public program: %d %v", status, body)
	}
	_, card := a.customer("northwind-coffee", "Maria")
	save := "/public/cards/" + card + "/google"
	status, body := a.do("POST", save, "", "")
	if url, _ := body["save_url"].(string); status != http.StatusOK || len(url) != len("https://pay.example/")+36 {
		t.Fatalf("save: %d %v", status, body)
	}
	a.refused(http.StatusNotFound, "card_not_found", "POST", "/public/cards/nonsense/google", "", "")

	wallets := "/brands/" + brand + "/wallets"
	status, body = a.do("GET", wallets, viewer, "")
	if g, _ := body["google"].(object); status != http.StatusOK || g["configured"] != true || len(g["problems"].([]any)) != 0 {
		t.Fatalf("wallets: %d %v", status, body)
	}
	a.refused(http.StatusNotFound, "brand_not_found", "GET", wallets, token(t, uuid.New()), "")

	a.google.err = &google.Error{Status: http.StatusTooManyRequests, Message: "slow down"}
	a.refused(http.StatusServiceUnavailable, "wallet_unavailable", "POST", save, "", "")
	a.google.err = &google.Error{Status: http.StatusForbidden, Message: "no permission"}
	a.refused(http.StatusBadGateway, "wallet_refused", "POST", save, "", "")
	for a.wallets.Workers()[0].RunNext(context.Background()) {
	}
	status, body = a.do("GET", wallets, viewer, "")
	if status != http.StatusOK {
		t.Fatalf("wallets: %d %v", status, body)
	}
}

func TestWithoutWallets(t *testing.T) {
	a := newAPI(t)
	brand, owner, _, viewer := a.brand("Northwind Coffee")
	if status, body := a.do("PUT", "/brands/"+brand+"/program", owner, programBody("")); status != http.StatusCreated {
		t.Fatalf("create: %d %v", status, body)
	}
	_, card := a.customer("northwind-coffee", "Maria")
	a.refused(http.StatusServiceUnavailable, "not_configured", "POST", "/public/cards/"+card+"/google", "", "")
	if status, body := a.do("GET", "/capabilities", viewer, ""); status != http.StatusOK || body["wallets"].(object)["google"] != false {
		t.Fatalf("capabilities: %d %v", status, body)
	}
	if status, body := a.do("GET", "/brands/"+brand+"/wallets", viewer, ""); status != http.StatusOK || body["google"].(object)["configured"] != false {
		t.Fatalf("wallets: %d %v", status, body)
	}
	if len(a.wallets.Workers()) != 0 {
		t.Error("a worker runs without a wallet")
	}
}
