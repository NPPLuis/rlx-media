package services

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// tokenIssuer must match the issuer the auth service signs with.
const tokenIssuer = "rlxmedia-auth"

// RoleAdmin is the account role that acts as owner on every brand.
const RoleAdmin = "admin"

// Claims is the content of an access token issued by the auth service.
type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

// UserID returns the token subject. It is a valid UUID for every token that
// passed ParseAccess.
func (c *Claims) UserID() uuid.UUID {
	return uuid.MustParse(c.Subject)
}

// Caller is who a request acts for.
func (c *Claims) Caller() Caller {
	return Caller{ID: c.UserID(), Admin: c.Role == RoleAdmin}
}

// TokenVerifier checks the access tokens issued by the auth service with
// the shared secret. This service never issues tokens.
type TokenVerifier struct {
	secret []byte
	now    func() time.Time
}

// NewTokenVerifier verifies tokens signed with secret.
func NewTokenVerifier(secret string) *TokenVerifier {
	return &TokenVerifier{secret: []byte(secret), now: time.Now}
}

// ParseAccess verifies the signature, issuer and expiry of an access token.
func (v *TokenVerifier) ParseAccess(raw string) (*Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(raw, &claims,
		func(*jwt.Token) (any, error) { return v.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(tokenIssuer),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(v.now),
	)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return nil, ErrInvalidToken
	}
	return &claims, nil
}
