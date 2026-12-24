package google

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	issuer = "3388000000012345678"
	email  = "cards@example-project.iam.gserviceaccount.com"
)

var key = sync.OnceValue(func() *rsa.PrivateKey {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return k
})

func keyFile(t *testing.T, change func(map[string]string)) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key())
	if err != nil {
		t.Fatal(err)
	}
	file := map[string]string{
		"type": "service_account", "client_email": email, "private_key_id": "key-1",
		"private_key": string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
	}
	if change != nil {
		change(file)
	}
	out, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// fake stands in for Google: it signs in service accounts and keeps classes
// and objects. Answers queued in refuse are given before it does any of that.
type fake struct {
	t       *testing.T
	kept    map[string]map[string]any
	signIns int
	tokens  map[string]bool
	calls   []string
	refuse  []int
}

func newFake(t *testing.T) (*fake, *Client) {
	t.Helper()
	f := &fake{t: t, kept: map[string]map[string]any{}, tokens: map[string]bool{}}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	client, err := New(issuer, keyFile(t, nil), server.Client())
	if err != nil {
		t.Fatal(err)
	}
	client.api, client.tokens = server.URL+"/v1", server.URL+"/token"
	return f, client
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/token" {
		f.signIn(w, r)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/v1/")
	f.calls = append(f.calls, r.Method+" "+path)
	fail := func(status int, message string) {
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]any{"error": map[string]any{"code": status, "message": message}})
	}
	if len(f.refuse) > 0 {
		status := f.refuse[0]
		f.refuse = f.refuse[1:]
		if status != 0 {
			fail(status, "refused by the test")
			return
		}
	}
	if !f.tokens[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")] {
		fail(http.StatusUnauthorized, "unknown token")
		return
	}
	var resource map[string]any
	if err := json.NewDecoder(r.Body).Decode(&resource); err != nil {
		f.t.Error(err)
	}
	kind, id, named := strings.Cut(path, "/")
	if !named {
		id, _ = resource["id"].(string)
	}
	_, exists := f.kept[kind+"/"+id]
	switch {
	case r.Method == http.MethodPut && !exists:
		fail(http.StatusNotFound, "resource not found")
	case r.Method == http.MethodPost && exists:
		fail(http.StatusConflict, "already exists")
	default:
		f.kept[kind+"/"+id] = resource
		json.NewEncoder(w).Encode(resource)
	}
}

// signIn checks an assertion the way the documentation describes it.
func (f *fake) signIn(w http.ResponseWriter, r *http.Request) {
	f.signIns++
	if got := r.FormValue("grant_type"); got != "urn:ietf:params:oauth:grant-type:jwt-bearer" {
		f.t.Errorf("grant_type = %q", got)
	}
	claims := verify(f.t, r.FormValue("assertion"))
	for name, want := range map[string]any{"iss": email, "scope": scope, "aud": "https://oauth2.googleapis.com/token"} {
		if claims[name] != want {
			f.t.Errorf("%s = %v, want %v", name, claims[name], want)
		}
	}
	if life := claims["exp"].(float64) - claims["iat"].(float64); life <= 0 || life > 3600 {
		f.t.Errorf("the assertion lives %v seconds", life)
	}
	token := "token-" + string(rune('0'+f.signIns))
	f.tokens[token] = true
	json.NewEncoder(w).Encode(map[string]any{"access_token": token, "expires_in": 3600, "token_type": "Bearer"})
}

// verify checks a token against the account's public key and returns its claims.
func verify(t *testing.T, token string) jwt.MapClaims {
	t.Helper()
	claims := jwt.MapClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(*jwt.Token) (any, error) { return &key().PublicKey, nil },
		jwt.WithValidMethods([]string{"RS256"}), jwt.WithoutClaimsValidation())
	if err != nil {
		t.Fatalf("token: %v", err)
	}
	if parsed.Header["kid"] != "key-1" {
		t.Errorf("kid = %v", parsed.Header["kid"])
	}
	return claims
}

func program() Program {
	return Program{
		ID: "program-1", Brand: "Northwind Coffee", Name: "Card de fidelitate", Language: "ro", LogoURL: "https://cards.example.com/logo-3.png",
		Background: "#3b2417", CustomerLabel: "Nume",
		Texts: []Text{{ID: "terms", Title: "Termeni", Body: "O cafea la 8 ștampile"}},
		Links: []Link{{Label: "Meniu", URL: "https://example.com/meniu"}},
	}
}

func card() Card {
	return Card{
		ID: "card-1", ProgramID: "program-1", Scan: "RLX:K7MP3XQA", Code: "K7MP3XQA", Customer: "Ana",
		Stamps: Count{"Ștampile", "5/8"}, Rewards: Count{"Premii", "0"},
		PictureURL: "https://cards.example.com/3/hero-5-of-8.png", PictureText: "5 din 8 ștampile", Language: "ro",
	}
}

// as reads JSON the way the fake keeps it, to compare with.
func as(t *testing.T, text string) map[string]any {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func same(t *testing.T, got map[string]any, want string) {
	t.Helper()
	g, _ := json.MarshalIndent(got, "", " ")
	w, _ := json.MarshalIndent(as(t, want), "", " ")
	if string(g) != string(w) {
		t.Errorf("got %s\nwant %s", g, w)
	}
}

func TestPutProgram(t *testing.T) {
	f, client := newFake(t)
	if err := client.PutProgram(t.Context(), program()); err != nil {
		t.Fatal(err)
	}
	same(t, f.kept["loyaltyClass/"+issuer+".program-1"], `{
		"id": "3388000000012345678.program-1", "issuerName": "Northwind Coffee", "programName": "Card de fidelitate",
		"programLogo": {"sourceUri": {"uri": "https://cards.example.com/logo-3.png"},
			"contentDescription": {"defaultValue": {"language": "ro", "value": "Northwind Coffee"}}},
		"hexBackgroundColor": "#3b2417", "accountNameLabel": "Nume", "reviewStatus": "UNDER_REVIEW",
		"multipleDevicesAndHoldersAllowedStatus": "ONE_USER_ALL_DEVICES",
		"textModulesData": [{"id": "terms", "header": "Termeni", "body": "O cafea la 8 ștampile"}],
		"linksModuleData": {"uris": [{"uri": "https://example.com/meniu", "description": "Meniu"}]}}`)

	changed := program()
	changed.Name, changed.Links = "Clubul de cafea", nil
	if err := client.PutProgram(t.Context(), changed); err != nil {
		t.Fatal(err)
	}
	kept := f.kept["loyaltyClass/"+issuer+".program-1"]
	if kept["programName"] != "Clubul de cafea" || kept["linksModuleData"] != nil {
		t.Errorf("after the change: %v", kept)
	}
	want := "PUT loyaltyClass/3388000000012345678.program-1, POST loyaltyClass, PUT loyaltyClass/3388000000012345678.program-1"
	if got := strings.Join(f.calls, ", "); got != want {
		t.Errorf("calls: %s, want %s", got, want)
	}
	if f.signIns != 1 {
		t.Errorf("signed in %d times for three requests", f.signIns)
	}
}

func TestPutCard(t *testing.T) {
	f, client := newFake(t)
	if err := client.PutCard(t.Context(), card(), false); err != nil {
		t.Fatal(err)
	}
	same(t, f.kept["loyaltyObject/"+issuer+".card-1"], `{
		"id": "3388000000012345678.card-1", "classId": "3388000000012345678.program-1", "state": "ACTIVE", "accountName": "Ana",
		"barcode": {"type": "QR_CODE", "value": "RLX:K7MP3XQA", "alternateText": "K7MP3XQA"},
		"loyaltyPoints": {"label": "Ștampile", "balance": {"string": "5/8"}},
		"secondaryLoyaltyPoints": {"label": "Premii", "balance": {"string": "0"}},
		"heroImage": {"sourceUri": {"uri": "https://cards.example.com/3/hero-5-of-8.png"},
			"contentDescription": {"defaultValue": {"language": "ro", "value": "5 din 8 ștampile"}}}}`)

	won := card()
	won.Rewards.Value = "1"
	if err := client.PutCard(t.Context(), won, true); err != nil {
		t.Fatal(err)
	}
	if got := f.kept["loyaltyObject/"+issuer+".card-1"]["notifyPreference"]; got != "NOTIFY_ON_UPDATE" {
		t.Errorf("notifyPreference = %v", got)
	}
	if err := client.DeleteCard(t.Context(), "card-1", "program-1"); err != nil {
		t.Fatal(err)
	}
	// Nothing about the customer is left.
	same(t, f.kept["loyaltyObject/"+issuer+".card-1"], `{
		"id": "3388000000012345678.card-1", "classId": "3388000000012345678.program-1", "state": "INACTIVE"}`)
	// One that never got there is not made for the sake of it.
	if err := client.DeleteCard(t.Context(), "card-2", "program-1"); err != nil || f.kept["loyaltyObject/"+issuer+".card-2"] != nil {
		t.Errorf("a card Google never had: %v, %v", err, f.kept["loyaltyObject/"+issuer+".card-2"])
	}
}

// The fourth notification of a day must not cost the customer the update.
func TestPutCardWithoutTheNotificationGoogleRefuses(t *testing.T) {
	f, client := newFake(t)
	if err := client.PutCard(t.Context(), card(), false); err != nil {
		t.Fatal(err)
	}
	f.refuse = []int{http.StatusTooManyRequests}
	won := card()
	won.Rewards.Value = "1"
	if err := client.PutCard(t.Context(), won, true); err != nil {
		t.Fatal(err)
	}
	kept := f.kept["loyaltyObject/"+issuer+".card-1"]
	if kept["notifyPreference"] != nil || kept["secondaryLoyaltyPoints"].(map[string]any)["balance"].(map[string]any)["string"] != "1" {
		t.Errorf("kept %v", kept)
	}
}

func TestPutWhenSomeoneElseCreatesItFirst(t *testing.T) {
	f, client := newFake(t)
	f.kept["loyaltyObject/"+issuer+".card-1"] = map[string]any{}
	f.refuse = []int{http.StatusNotFound}
	if err := client.PutCard(t.Context(), card(), false); err != nil {
		t.Fatal(err)
	}
	if f.kept["loyaltyObject/"+issuer+".card-1"]["accountName"] != "Ana" {
		t.Error("the card was not updated")
	}
}

func TestSignsInAgain(t *testing.T) {
	f, client := newFake(t)
	put := func(want int, when string) {
		t.Helper()
		if err := client.PutCard(t.Context(), card(), false); err != nil {
			t.Fatal(err)
		}
		if f.signIns != want {
			t.Errorf("%s: signed in %d times, want %d", when, f.signIns, want)
		}
	}
	put(1, "at first")
	put(1, "with a token that works")
	clear(f.tokens)
	put(2, "after the token was withdrawn")
	now := time.Now()
	client.now = func() time.Time { return now.Add(time.Hour - 30*time.Second) }
	put(3, "just before the token expires")
}

func TestRefusals(t *testing.T) {
	tests := []struct {
		name      string
		status    int
		temporary bool
	}{
		{"a bad field", http.StatusBadRequest, false},
		{"an issuer the account may not use", http.StatusForbidden, false},
		{"too many requests", http.StatusTooManyRequests, true},
		{"a problem at Google", http.StatusInternalServerError, true},
		{"Google is down", http.StatusServiceUnavailable, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, client := newFake(t)
			f.refuse = []int{tt.status}
			err := client.PutCard(t.Context(), card(), false)
			var refused *Error
			if !errors.As(err, &refused) || refused.Status != tt.status || refused.Message != "refused by the test" {
				t.Fatalf("error = %v", err)
			}
			if Temporary(err) != tt.temporary {
				t.Errorf("Temporary = %v, want %v", !tt.temporary, tt.temporary)
			}
		})
	}

	t.Run("no connection", func(t *testing.T) {
		_, client := newFake(t)
		client.tokens = "http://127.0.0.1:1/token"
		if err := client.PutProgram(t.Context(), program()); err == nil || !Temporary(err) {
			t.Errorf("error = %v, want a temporary one", err)
		}
	})
	t.Run("a sign-in that is refused", func(t *testing.T) {
		_, client := newFake(t)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			io.WriteString(w, `{"error": "invalid_grant", "error_description": "Invalid JWT Signature."}`)
		}))
		t.Cleanup(server.Close)
		client.tokens = server.URL
		err := client.PutProgram(t.Context(), program())
		if err == nil || Temporary(err) || !strings.Contains(err.Error(), "invalid_grant: Invalid JWT Signature.") {
			t.Errorf("error = %v", err)
		}
	})
	if Temporary(nil) {
		t.Error("no error is not a temporary one")
	}
}

func TestSaveURL(t *testing.T) {
	_, client := newFake(t)
	address, err := client.SaveURL("0193a000-0000-7000-8000-000000000001", "0193a000-0000-7000-8000-000000000002")
	if err != nil {
		t.Fatal(err)
	}
	token, ok := strings.CutPrefix(address, "https://pay.google.com/gp/v/save/")
	if !ok || len(token) > 1800 {
		t.Fatalf("%d characters: %s", len(token), address)
	}
	claims := verify(t, token)
	delete(claims, "iat")
	same(t, claims, `{"iss": "cards@example-project.iam.gserviceaccount.com", "aud": "google", "typ": "savetowallet", "origins": [],
		"payload": {"loyaltyObjects": [{"id": "3388000000012345678.0193a000-0000-7000-8000-000000000001",
			"classId": "3388000000012345678.0193a000-0000-7000-8000-000000000002"}]}}`)
}

func TestNewRefusesCredentialsItCannotUse(t *testing.T) {
	good := keyFile(t, nil)
	tests := []struct {
		name, issuer string
		file         []byte
	}{
		{"no issuer", "", good},
		{"an issuer that is not a number", "BCR2DN4T", good},
		{"no file", issuer, nil},
		{"not a key file", issuer, []byte(`{"installed": {}}`)},
		{"another kind of account", issuer, keyFile(t, func(f map[string]string) { f["type"] = "authorized_user" })},
		{"no key", issuer, keyFile(t, func(f map[string]string) { f["private_key"] = "top secret" })},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.issuer, tt.file, http.DefaultClient)
			if err == nil {
				t.Fatal("no error")
			}
			if strings.Contains(err.Error(), "secret") {
				t.Errorf("the error gives away the file: %v", err)
			}
		})
	}
}
