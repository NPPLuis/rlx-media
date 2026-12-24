package services

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"
)

const (
	// codeAlphabet leaves out I and O, 0 and 1, so a code can be read out
	// and typed without mistakes. It has 32 characters, 5 bits each.
	codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	codeLength   = 8
)

// newCode returns a random card code.
func newCode() string { return randomString(codeLength) }

func randomString(n int) string {
	b := make([]byte, n)
	// Read never fails: it stops the program when the system has no
	// randomness to give.
	rand.Read(b)
	for i := range b {
		b[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(b)
}

// cleanCode takes the spaces, hyphens and lower case out of a code a person
// typed. What is left may still not be a code.
func cleanCode(raw string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToUpper(r)
	}, raw)
}

// parseCode reads a code the way people write it, such as "k7p4 qx2m", and
// reports whether it can be one.
func parseCode(raw string) (string, bool) {
	code := cleanCode(raw)
	return code, len(code) == codeLength && codeCharacters(code)
}

func codeCharacters(s string) bool {
	return strings.Trim(s, codeAlphabet) == ""
}

// The prefixes keep the uses of the one secret apart, so a token made for one
// is worth nothing for another.
const (
	// viewPrefix is for the tokens of the customer's page.
	viewPrefix = "view"
	// applePrefix is for the tokens a card in Apple Wallet proves itself with.
	applePrefix = "apple"
)

// CardTokens makes and checks the tokens that open a customer's own card.
// Whoever has one can see and delete the card, so a token must never be put
// in a QR code or a log.
type CardTokens struct {
	secret []byte
}

// NewCardTokens signs tokens with secret.
func NewCardTokens(secret string) *CardTokens {
	return &CardTokens{secret: []byte(secret)}
}

// View returns the token of a card's page: the card's ID and its signature.
func (t *CardTokens) View(cardID uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(append(cardID[:], t.sign(viewPrefix, cardID)...))
}

// ParseView returns the card a token of its page belongs to. A token that
// was not made here is ErrCardNotFound.
func (t *CardTokens) ParseView(token string) (uuid.UUID, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != len(uuid.UUID{})+sha256.Size {
		return uuid.Nil, ErrCardNotFound
	}
	id := uuid.UUID(raw[:len(uuid.UUID{})])
	if !hmac.Equal(raw[len(id):], t.sign(viewPrefix, id)) {
		return uuid.Nil, ErrCardNotFound
	}
	return id, nil
}

// Apple returns the token a card in Apple Wallet proves itself with. The card
// is named next to it, so it holds only the signature.
func (t *CardTokens) Apple(cardID uuid.UUID) string {
	return base64.RawURLEncoding.EncodeToString(t.sign(applePrefix, cardID))
}

// CheckApple reports whether token is the one of the card.
func (t *CardTokens) CheckApple(cardID uuid.UUID, token string) bool {
	return hmac.Equal([]byte(token), []byte(t.Apple(cardID)))
}

func (t *CardTokens) sign(prefix string, cardID uuid.UUID) []byte {
	mac := hmac.New(sha256.New, t.secret)
	mac.Write([]byte(prefix))
	mac.Write(cardID[:])
	return mac.Sum(nil)
}

// maxSlugName leaves room for a suffix in the 60 characters of a slug.
const maxSlugName = 50

// slugify turns a name into the readable part of an address: "Cafeneaua
// Boabă" becomes "cafeneaua-boaba". It is empty when the name has no letter
// or digit an address can show.
func slugify(name string) string {
	var b strings.Builder
	// NFD splits ă into a and its accent, which is then dropped.
	for _, r := range norm.NFD.String(strings.ToLower(name)) {
		switch {
		case r >= 'a' && r <= 'z' || r >= '0' && r <= '9':
			b.WriteRune(r)
		case unicode.Is(unicode.Mn, r):
		case b.Len() > 0 && !strings.HasSuffix(b.String(), "-"):
			b.WriteByte('-')
		}
		if b.Len() >= maxSlugName {
			break
		}
	}
	return strings.Trim(b.String(), "-")
}

// slugCandidate returns the address to try for a program: the brand's name
// alone at first, then with a random ending when that is taken.
func slugCandidate(brandName string, attempt int) string {
	name := slugify(brandName)
	if name != "" && attempt == 0 {
		return name
	}
	if name == "" {
		name = "card"
	}
	return name + "-" + strings.ToLower(randomString(6))
}
