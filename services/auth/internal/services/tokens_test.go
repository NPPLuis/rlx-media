package services

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func TestAccessTokenRoundTrip(t *testing.T) {
	tokens := NewTokenService(testSecret, 15*time.Minute)
	user := &models.User{ID: uuid.New(), Role: models.RoleAdmin}

	raw, expiresAt, err := tokens.IssueAccess(user)
	if err != nil {
		t.Fatalf("IssueAccess: %v", err)
	}
	if got := time.Until(expiresAt); got < 14*time.Minute || got > 15*time.Minute {
		t.Errorf("expires in %v, want about 15m", got)
	}

	claims, err := tokens.ParseAccess(raw)
	if err != nil {
		t.Fatalf("ParseAccess: %v", err)
	}
	if claims.UserID() != user.ID {
		t.Errorf("user ID = %v, want %v", claims.UserID(), user.ID)
	}
	if claims.Role != models.RoleAdmin {
		t.Errorf("role = %q, want %q", claims.Role, models.RoleAdmin)
	}
}

func TestParseAccessRejects(t *testing.T) {
	user := &models.User{ID: uuid.New(), Role: models.RoleMember}
	tokens := NewTokenService(testSecret, 15*time.Minute)
	valid, _, err := tokens.IssueAccess(user)
	if err != nil {
		t.Fatal(err)
	}

	expired := NewTokenService(testSecret, 15*time.Minute)
	expired.now = func() time.Time { return time.Now().Add(-time.Hour) }
	expiredToken, _, err := expired.IssueAccess(user)
	if err != nil {
		t.Fatal(err)
	}

	otherSecret, _, err := NewTokenService("another-secret-of-at-least-32-chars!", 15*time.Minute).IssueAccess(user)
	if err != nil {
		t.Fatal(err)
	}

	cases := map[string]string{
		"empty":        "",
		"garbage":      "not-a-token",
		"expired":      expiredToken,
		"other secret": otherSecret,
		"tampered":     valid[:len(valid)-2] + "xx",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := tokens.ParseAccess(raw); !errors.Is(err, ErrInvalidToken) {
				t.Errorf("ParseAccess error = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestRefreshTokensAreUniqueAndHashed(t *testing.T) {
	raw1, hash1, err := NewRefresh()
	if err != nil {
		t.Fatal(err)
	}
	raw2, hash2, err := NewRefresh()
	if err != nil {
		t.Fatal(err)
	}
	if raw1 == raw2 || hash1 == hash2 {
		t.Error("two refresh tokens are identical")
	}
	if hash1 == raw1 {
		t.Error("the stored hash equals the raw token")
	}
	if HashRefresh(raw1) != hash1 {
		t.Error("HashRefresh does not reproduce the stored hash")
	}
}

func TestNormalizeEmail(t *testing.T) {
	if got := NormalizeEmail("  Ana@Example.COM "); got != "ana@example.com" {
		t.Errorf("NormalizeEmail = %q", got)
	}
}
