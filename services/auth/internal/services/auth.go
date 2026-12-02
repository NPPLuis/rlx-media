package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
)

// dummyHash is compared against when the email is unknown, so a login takes
// the same time whether or not the account exists.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("rlxmedia-dummy-password"), bcrypt.DefaultCost)

// Session is what a client receives after signing in.
type Session struct {
	User             *models.User
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}

type RegisterInput struct {
	Email    string
	Password string
	Name     string
}

// AuthService registers users and manages their sessions.
type AuthService struct {
	store      *repositories.Store
	tokens     *TokenService
	refreshTTL time.Duration
}

func NewAuthService(store *repositories.Store, tokens *TokenService, refreshTTL time.Duration) *AuthService {
	return &AuthService{store: store, tokens: tokens, refreshTTL: refreshTTL}
}

// Register creates a member account and signs it in.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*Session, error) {
	var session *Session
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		user, err := createUser(ctx, tx, in, models.RoleMember)
		if err != nil {
			return err
		}
		session, err = s.openSession(ctx, tx, user)
		return err
	})
	return session, err
}

// Login checks the credentials and opens a new session.
func (s *AuthService) Login(ctx context.Context, email, password string) (*Session, error) {
	user, err := s.store.Users.FindByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, repositories.ErrNotFound) {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}
	return s.openSession(ctx, s.store, user)
}

// Refresh trades a refresh token for a new session. Each refresh token works
// once. Presenting one that was already used revokes every session of the
// user, since it means the token leaked.
func (s *AuthService) Refresh(ctx context.Context, rawToken string) (*Session, error) {
	stored, err := s.store.RefreshTokens.FindByHash(ctx, HashRefresh(rawToken))
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if stored.RevokedAt != nil {
		if err := s.store.RefreshTokens.RevokeAllForUser(ctx, stored.UserID, now); err != nil {
			return nil, err
		}
		return nil, ErrInvalidToken
	}
	if !stored.ExpiresAt.After(now) {
		return nil, ErrInvalidToken
	}

	var session *Session
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		revoked, err := tx.RefreshTokens.Revoke(ctx, stored.ID, now)
		if err != nil {
			return err
		}
		if !revoked {
			return ErrInvalidToken
		}
		user, err := tx.Users.FindByID(ctx, stored.UserID)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrInvalidToken
		}
		if err != nil {
			return err
		}
		session, err = s.openSession(ctx, tx, user)
		return err
	})
	return session, err
}

// Logout revokes one refresh token. An unknown token is not an error, so the
// call is safe to repeat.
func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	stored, err := s.store.RefreshTokens.FindByHash(ctx, HashRefresh(rawToken))
	if errors.Is(err, repositories.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = s.store.RefreshTokens.Revoke(ctx, stored.ID, time.Now().UTC())
	return err
}

// EnsureAdmin creates the first administrator when the email is not
// registered yet. An existing account is left untouched.
func (s *AuthService) EnsureAdmin(ctx context.Context, email, password string) (created bool, err error) {
	if _, err := s.store.Users.FindByEmail(ctx, NormalizeEmail(email)); err == nil {
		return false, nil
	} else if !errors.Is(err, repositories.ErrNotFound) {
		return false, err
	}
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		_, err := createUser(ctx, tx, RegisterInput{Email: email, Password: password, Name: "Administrator"}, models.RoleAdmin)
		return err
	})
	return err == nil, err
}

func (s *AuthService) openSession(ctx context.Context, store *repositories.Store, user *models.User) (*Session, error) {
	access, accessExpiresAt, err := s.tokens.IssueAccess(user)
	if err != nil {
		return nil, err
	}
	raw, hash, err := NewRefresh()
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	refresh := &models.RefreshToken{
		ID:        id,
		UserID:    user.ID,
		TokenHash: hash,
		ExpiresAt: now.Add(s.refreshTTL),
		CreatedAt: now,
	}
	if err := store.RefreshTokens.Create(ctx, refresh); err != nil {
		return nil, err
	}
	return &Session{
		User:             user,
		AccessToken:      access,
		AccessExpiresAt:  accessExpiresAt,
		RefreshToken:     raw,
		RefreshExpiresAt: refresh.ExpiresAt,
	}, nil
}

// createUser inserts the account and its user.registered event together.
func createUser(ctx context.Context, tx *repositories.Store, in RegisterInput, role string) (*models.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	user := &models.User{
		ID:           id,
		Email:        NormalizeEmail(in.Email),
		PasswordHash: string(hash),
		Name:         strings.TrimSpace(in.Name),
		Role:         role,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := tx.Users.Create(ctx, user); err != nil {
		if errors.Is(err, repositories.ErrDuplicate) {
			return nil, ErrEmailTaken
		}
		return nil, err
	}
	event, err := events.UserChanged(events.TypeUserRegistered, user, now)
	if err != nil {
		return nil, err
	}
	return user, tx.Outbox.Create(ctx, event)
}

// NormalizeEmail is the form emails are stored and looked up in.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
