package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

type fixture struct {
	store  *repositories.Store
	auth   *AuthService
	users  *UserService
	tokens *TokenService
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	store := repositories.NewStore(databasetest.Open(t))
	tokens := NewTokenService(testSecret, 15*time.Minute)
	return &fixture{
		store:  store,
		auth:   NewAuthService(store, tokens, time.Hour),
		users:  NewUserService(store),
		tokens: tokens,
	}
}

func (f *fixture) register(t *testing.T, email, name string) *Session {
	t.Helper()
	s, err := f.auth.Register(context.Background(), RegisterInput{Email: email, Password: "correct-horse", Name: name})
	if err != nil {
		t.Fatalf("register %s: %v", email, err)
	}
	return s
}

func (f *fixture) admin(t *testing.T, email string) *models.User {
	t.Helper()
	ctx := context.Background()
	if _, err := f.auth.EnsureAdmin(ctx, email, "admin-password"); err != nil {
		t.Fatalf("ensure admin: %v", err)
	}
	u, err := f.store.Users.FindByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// outbox returns the unpublished events, oldest first.
func (f *fixture) outbox(t *testing.T) []models.OutboxEvent {
	t.Helper()
	var out []models.OutboxEvent
	err := f.store.Transaction(context.Background(), func(tx *repositories.Store) error {
		var err error
		out, err = tx.Outbox.LockUnpublished(context.Background(), 1000)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func eventTypes(evs []models.OutboxEvent) []string {
	types := make([]string, len(evs))
	for i, e := range evs {
		types[i] = e.Type
	}
	return types
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestRegister(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	s := f.register(t, "  Ana@Example.COM ", "  Ana  ")
	if s.User.Email != "ana@example.com" || s.User.Name != "Ana" || s.User.Role != models.RoleMember {
		t.Errorf("user = %+v, want normalized member", s.User)
	}
	if s.User.PasswordHash == "correct-horse" || s.User.PasswordHash == "" {
		t.Error("password was not hashed")
	}
	claims, err := f.tokens.ParseAccess(s.AccessToken)
	if err != nil || claims.UserID() != s.User.ID || claims.Role != models.RoleMember {
		t.Errorf("access token claims = %+v, %v", claims, err)
	}

	stored, err := f.store.RefreshTokens.FindByHash(ctx, HashRefresh(s.RefreshToken))
	if err != nil {
		t.Fatalf("refresh token not stored by hash: %v", err)
	}
	if stored.TokenHash == s.RefreshToken {
		t.Error("refresh token stored in plain text")
	}

	evs := f.outbox(t)
	if !sameStrings(eventTypes(evs), []string{events.TypeUserRegistered}) {
		t.Fatalf("outbox = %v, want one user.registered", eventTypes(evs))
	}
	ev := evs[0]
	if ev.Topic != events.TopicUsers || ev.Key != s.User.ID.String() {
		t.Errorf("event topic/key = %s/%s", ev.Topic, ev.Key)
	}
	var env struct {
		ID   uuid.UUID       `json:"id"`
		Type string          `json:"type"`
		Data events.UserData `json:"data"`
	}
	if err := json.Unmarshal(ev.Payload, &env); err != nil {
		t.Fatal(err)
	}
	if env.ID != ev.ID || env.Type != events.TypeUserRegistered || env.Data.Email != "ana@example.com" {
		t.Errorf("envelope = %+v", env)
	}
	if containsKey(ev.Payload, "password_hash") {
		t.Error("event leaks the password hash")
	}

	_, err = f.auth.Register(ctx, RegisterInput{Email: "ANA@example.com", Password: "another-pass", Name: "Other"})
	if !errors.Is(err, ErrEmailTaken) {
		t.Errorf("duplicate register err = %v, want ErrEmailTaken", err)
	}
	if n := len(f.outbox(t)); n != 1 {
		t.Errorf("outbox has %d events after a failed register, want 1", n)
	}
}

func containsKey(payload []byte, key string) bool {
	var env struct {
		Data map[string]any `json:"data"`
	}
	if json.Unmarshal(payload, &env) != nil {
		return false
	}
	_, ok := env.Data[key]
	return ok
}

// TestOutboxRollsBackWithChange shows an event is never left behind for a
// change that was rolled back, and the other way round.
func TestOutboxRollsBackWithChange(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	boom := errors.New("boom")

	err := f.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := createUser(ctx, tx, RegisterInput{Email: "ghost@example.com", Password: "correct-horse", Name: "Ghost"}, models.RoleMember); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("transaction err = %v", err)
	}
	if _, err := f.store.Users.FindByEmail(ctx, "ghost@example.com"); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("user survived the rollback: %v", err)
	}
	if n := len(f.outbox(t)); n != 0 {
		t.Errorf("outbox has %d events after a rollback, want 0", n)
	}
}

func TestLogin(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.register(t, "ana@example.com", "Ana")

	cases := []struct {
		name, email, password string
		wantErr               error
	}{
		{"correct", "ana@example.com", "correct-horse", nil},
		{"email in another case", " ANA@example.com", "correct-horse", nil},
		{"wrong password", "ana@example.com", "wrong-horse", ErrInvalidCredentials},
		{"unknown email", "bob@example.com", "correct-horse", ErrInvalidCredentials},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := f.auth.Login(ctx, tc.email, tc.password)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && (s.AccessToken == "" || s.RefreshToken == "") {
				t.Error("session is missing tokens")
			}
		})
	}
	if n := len(f.outbox(t)); n != 1 {
		t.Errorf("login wrote events: outbox has %d, want 1", n)
	}
}

func TestRefreshRotatesAndDetectsReuse(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	first := f.register(t, "ana@example.com", "Ana")
	other, err := f.auth.Login(ctx, "ana@example.com", "correct-horse")
	if err != nil {
		t.Fatal(err)
	}

	second, err := f.auth.Refresh(ctx, first.RefreshToken)
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}
	if second.RefreshToken == first.RefreshToken {
		t.Error("refresh token was not rotated")
	}

	if _, err := f.auth.Refresh(ctx, first.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("reused token err = %v, want ErrInvalidToken", err)
	}
	// Reuse means the token leaked, so every session of the user ends.
	for name, raw := range map[string]string{"rotated": second.RefreshToken, "other device": other.RefreshToken} {
		if _, err := f.auth.Refresh(ctx, raw); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("%s session still works after reuse: %v", name, err)
		}
	}

	if _, err := f.auth.Refresh(ctx, "not-a-token"); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("unknown token err = %v", err)
	}
}

func TestRefreshExpired(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	short := NewAuthService(f.store, f.tokens, -time.Minute)
	s, err := short.Register(ctx, RegisterInput{Email: "ana@example.com", Password: "correct-horse", Name: "Ana"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.auth.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("expired token err = %v, want ErrInvalidToken", err)
	}
}

func TestRefreshAfterAccountDeleted(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.register(t, "ana@example.com", "Ana")
	if err := f.users.Delete(ctx, s.User.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.auth.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("err = %v, want ErrInvalidToken", err)
	}
}

func TestLogout(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.register(t, "ana@example.com", "Ana")

	for i := range 2 {
		if err := f.auth.Logout(ctx, s.RefreshToken); err != nil {
			t.Fatalf("logout #%d: %v", i+1, err)
		}
	}
	if err := f.auth.Logout(ctx, "unknown"); err != nil {
		t.Errorf("logout with an unknown token: %v", err)
	}
	if _, err := f.auth.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("refresh after logout err = %v", err)
	}
}

func TestChangePassword(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.register(t, "ana@example.com", "Ana")
	id := s.User.ID

	if err := f.users.ChangePassword(ctx, id, "wrong-horse", "new-password"); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong current password err = %v", err)
	}
	if _, err := f.auth.Refresh(ctx, s.RefreshToken); err != nil {
		t.Fatalf("a failed change signed the user out: %v", err)
	}
	s, err := f.auth.Login(ctx, "ana@example.com", "correct-horse")
	if err != nil {
		t.Fatal(err)
	}

	if err := f.users.ChangePassword(ctx, id, "correct-horse", "new-password"); err != nil {
		t.Fatalf("change: %v", err)
	}
	if _, err := f.auth.Refresh(ctx, s.RefreshToken); !errors.Is(err, ErrInvalidToken) {
		t.Errorf("old session survived the change: %v", err)
	}
	if _, err := f.auth.Login(ctx, "ana@example.com", "correct-horse"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("old password still works: %v", err)
	}
	if _, err := f.auth.Login(ctx, "ana@example.com", "new-password"); err != nil {
		t.Errorf("new password rejected: %v", err)
	}
	if err := f.users.ChangePassword(ctx, uuid.Must(uuid.NewV7()), "x", "new-password"); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("unknown user err = %v", err)
	}
}

func TestUpdateProfile(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	id := f.register(t, "ana@example.com", "Ana").User.ID
	str := func(s string) *string { return &s }
	yes := true

	u, err := f.users.UpdateProfile(ctx, id, ProfileUpdate{Name: str(" Ana Pop "), Bio: str(" Films. "), IsPrivate: &yes})
	if err != nil {
		t.Fatal(err)
	}
	if u.Name != "Ana Pop" || u.Bio != "Films." || !u.IsPrivate || u.AvatarURL != "" {
		t.Errorf("user = %+v", u)
	}
	reloaded, err := f.users.Get(ctx, id)
	if err != nil || reloaded.Name != "Ana Pop" || !reloaded.IsPrivate {
		t.Errorf("not saved: %+v, %v", reloaded, err)
	}

	// The same values again change nothing and announce nothing.
	if _, err := f.users.UpdateProfile(ctx, id, ProfileUpdate{Name: str("Ana Pop")}); err != nil {
		t.Fatal(err)
	}
	want := []string{events.TypeUserRegistered, events.TypeUserUpdated}
	if got := eventTypes(f.outbox(t)); !sameStrings(got, want) {
		t.Errorf("outbox = %v, want %v", got, want)
	}

	if _, err := f.users.UpdateProfile(ctx, uuid.Must(uuid.NewV7()), ProfileUpdate{Name: str("X")}); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("unknown user err = %v", err)
	}
}

func TestLastAdminRule(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	first := f.admin(t, "admin@example.com")

	if _, err := f.users.SetRole(ctx, first.ID, models.RoleMember); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("demoting the last admin err = %v", err)
	}
	if err := f.users.Delete(ctx, first.ID); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("deleting the last admin err = %v", err)
	}
	if got := eventTypes(f.outbox(t)); !sameStrings(got, []string{events.TypeUserRegistered}) {
		t.Errorf("refused changes wrote events: %v", got)
	}

	second := f.register(t, "bob@example.com", "Bob").User
	u, err := f.users.SetRole(ctx, second.ID, models.RoleAdmin)
	if err != nil || u.Role != models.RoleAdmin {
		t.Fatalf("promote: %+v, %v", u, err)
	}
	if _, err := f.users.SetRole(ctx, first.ID, models.RoleMember); err != nil {
		t.Fatalf("demote with another admin: %v", err)
	}
	if err := f.users.Delete(ctx, second.ID); !errors.Is(err, ErrLastAdmin) {
		t.Errorf("second admin became the last one, delete err = %v", err)
	}

	want := []string{events.TypeUserRegistered, events.TypeUserRegistered, events.TypeUserUpdated, events.TypeUserUpdated}
	if got := eventTypes(f.outbox(t)); !sameStrings(got, want) {
		t.Errorf("outbox = %v, want %v", got, want)
	}
}

func TestDelete(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	s := f.register(t, "ana@example.com", "Ana")
	id := s.User.ID

	if err := f.users.Delete(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := f.users.Get(ctx, id); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("get after delete err = %v", err)
	}
	if _, err := f.store.RefreshTokens.FindByHash(ctx, HashRefresh(s.RefreshToken)); !errors.Is(err, repositories.ErrNotFound) {
		t.Errorf("refresh tokens were not removed with the account: %v", err)
	}
	evs := f.outbox(t)
	if got := eventTypes(evs); !sameStrings(got, []string{events.TypeUserRegistered, events.TypeUserDeleted}) {
		t.Fatalf("outbox = %v", got)
	}
	if evs[1].Key != id.String() {
		t.Errorf("deleted event key = %s, want %s", evs[1].Key, id)
	}
	if err := f.users.Delete(ctx, id); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("second delete err = %v", err)
	}
	// The email is free again.
	f.register(t, "ana@example.com", "Ana again")
}

func TestEnsureAdmin(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()

	created, err := f.auth.EnsureAdmin(ctx, "Admin@Example.com", "admin-password")
	if err != nil || !created {
		t.Fatalf("first call: created=%v err=%v", created, err)
	}
	created, err = f.auth.EnsureAdmin(ctx, "admin@example.com", "other-password")
	if err != nil || created {
		t.Fatalf("second call: created=%v err=%v", created, err)
	}
	if _, err := f.auth.Login(ctx, "admin@example.com", "admin-password"); err != nil {
		t.Errorf("the existing admin was changed: %v", err)
	}
}

func TestListUsers(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	f.admin(t, "admin@example.com")
	for _, p := range [][2]string{
		{"carla@example.com", "Carla"},
		{"ana@example.com", "ana"},
		{"bob@studio.test", "Bob"},
		{"percent@example.com", "100% Dan"},
	} {
		f.register(t, p[0], p[1])
	}

	names := func(us []models.User) []string {
		out := make([]string, len(us))
		for i, u := range us {
			out[i] = u.Name
		}
		return out
	}
	cases := []struct {
		name      string
		filter    repositories.UserFilter
		want      []string
		wantTotal int64
	}{
		{"newest first by default", repositories.UserFilter{Page: 1, PerPage: 10},
			[]string{"100% Dan", "Bob", "ana", "Carla", "Administrator"}, 5},
		{"name ascending ignores case", repositories.UserFilter{Sort: "name", Page: 1, PerPage: 10},
			[]string{"100% Dan", "Administrator", "ana", "Bob", "Carla"}, 5},
		{"email descending", repositories.UserFilter{Sort: "-email", Page: 1, PerPage: 2},
			[]string{"100% Dan", "Carla"}, 5},
		{"second page", repositories.UserFilter{Sort: "created_at", Page: 2, PerPage: 2},
			[]string{"ana", "Bob"}, 5},
		{"query matches email", repositories.UserFilter{Query: "STUDIO", Page: 1, PerPage: 10},
			[]string{"Bob"}, 1},
		{"query escapes LIKE wildcards", repositories.UserFilter{Query: "%", Page: 1, PerPage: 10},
			[]string{"100% Dan"}, 1},
		{"role filter", repositories.UserFilter{Role: models.RoleAdmin, Page: 1, PerPage: 10},
			[]string{"Administrator"}, 1},
		{"unknown sort falls back to newest", repositories.UserFilter{Sort: "password_hash; drop table users", Page: 1, PerPage: 1},
			[]string{"100% Dan"}, 5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			users, total, err := f.users.List(ctx, tc.filter)
			if err != nil {
				t.Fatal(err)
			}
			if got := names(users); !sameStrings(got, tc.want) || total != tc.wantTotal {
				t.Errorf("got %v (total %d), want %v (total %d)", got, total, tc.want, tc.wantTotal)
			}
		})
	}
}
