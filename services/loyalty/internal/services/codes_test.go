package services

import (
	"encoding/base64"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestNewCode(t *testing.T) {
	if len(codeAlphabet) != 32 || strings.ContainsAny(codeAlphabet, "IO01") {
		t.Fatalf("alphabet = %q", codeAlphabet)
	}
	seen := map[string]bool{}
	for range 2000 {
		code := newCode()
		if parsed, ok := parseCode(code); !ok || parsed != code {
			t.Fatalf("code %q is not one", code)
		}
		seen[code] = true
	}
	if len(seen) != 2000 {
		t.Fatalf("%d different codes in 2000", len(seen))
	}
}

func TestParseCode(t *testing.T) {
	tests := []struct {
		raw  string
		want string
		ok   bool
	}{
		{"K7P4QX2M", "K7P4QX2M", true},
		{"k7p4qx2m", "K7P4QX2M", true},
		{" k7p4 qx2m\n", "K7P4QX2M", true},
		{"K7P4-QX2M", "K7P4QX2M", true},
		{"", "", false},
		{"K7P4QX2", "", false},
		{"K7P4QX2MM", "", false},
		{"K7P4QX2O", "", false},
		{"K7P4QX21", "", false},
		{"K7P4QX2%", "", false},
		{"RLX:K7P4", "", false},
		{"K7P4QXș", "", false},
	}
	for _, tt := range tests {
		got, ok := parseCode(tt.raw)
		if ok != tt.ok || ok && got != tt.want {
			t.Errorf("parseCode(%q) = %q, %v, want %q, %v", tt.raw, got, ok, tt.want, tt.ok)
		}
	}
}

func TestCardTokens(t *testing.T) {
	tokens := NewCardTokens("card-secret-0123456789abcdef0123456789")
	id := uuid.Must(uuid.NewV7())
	token := tokens.View(id)
	if got, err := tokens.ParseView(token); err != nil || got != id {
		t.Fatalf("ParseView = %v, %v, want %v", got, err, id)
	}
	if strings.ContainsAny(token, "+/=") {
		t.Fatalf("token %q needs escaping in an address", token)
	}

	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		t.Fatal(err)
	}
	flip := func(i int) string {
		b := append([]byte(nil), raw...)
		b[i] ^= 1
		return base64.RawURLEncoding.EncodeToString(b)
	}
	other := uuid.Must(uuid.NewV7())
	refused := map[string]string{
		"empty":                  "",
		"not base64":             "not a token!",
		"the ID alone":           base64.RawURLEncoding.EncodeToString(id[:]),
		"another card's ID":      base64.RawURLEncoding.EncodeToString(append(other[:], raw[16:]...)),
		"changed ID":             flip(0),
		"changed signature":      flip(16),
		"changed last byte":      flip(len(raw) - 1),
		"cut short":              base64.RawURLEncoding.EncodeToString(raw[:len(raw)-1]),
		"signed with the ID too": base64.RawURLEncoding.EncodeToString(append(append([]byte(nil), raw...), 0)),
		"another secret":         NewCardTokens("other-secret-0123456789abcdef012345678").View(id),
		"another purpose":        base64.RawURLEncoding.EncodeToString(append(id[:], tokens.sign("apple", id)...)),
	}
	for name, token := range refused {
		if got, err := tokens.ParseView(token); err != ErrCardNotFound || got != uuid.Nil {
			t.Errorf("%s: ParseView = %v, %v", name, got, err)
		}
	}
}

func TestSlugify(t *testing.T) {
	tests := map[string]string{
		"Northwind Coffee":        "northwind-coffee",
		"Cafeneaua Boabă":         "cafeneaua-boaba",
		"  ȘTEFAN & Țuică, 24/7 ": "stefan-tuica-24-7",
		"Şi cu sedilă ţ":          "si-cu-sedila-t",
		"Crème brûlée":            "creme-brulee",
		"---":                     "",
		"東京":                      "",
		"":                        "",
		strings.Repeat("a", 80):   strings.Repeat("a", maxSlugName),
		strings.Repeat("ab ", 40): strings.TrimSuffix(strings.Repeat("ab-", 17)[:maxSlugName], "-"),
	}
	for name, want := range tests {
		if got := slugify(name); got != want {
			t.Errorf("slugify(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestSlugCandidate(t *testing.T) {
	if got := slugCandidate("Northwind Coffee", 0); got != "northwind-coffee" {
		t.Errorf("first candidate = %q", got)
	}
	for _, tt := range []struct {
		name    string
		attempt int
		prefix  string
	}{
		{"Northwind Coffee", 1, "northwind-coffee-"},
		{"東京", 0, "card-"},
		{strings.Repeat("a", 80), 1, strings.Repeat("a", maxSlugName) + "-"},
	} {
		a, b := slugCandidate(tt.name, tt.attempt), slugCandidate(tt.name, tt.attempt)
		if !strings.HasPrefix(a, tt.prefix) || len(a) > 60 || a == b {
			t.Errorf("candidates for %q = %q, %q", tt.name, a, b)
		}
	}
}
