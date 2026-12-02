package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/repositories"
)

// followEvents returns the follow events in the outbox, oldest first.
func (f *fixture) followEvents(t *testing.T) []models.OutboxEvent {
	t.Helper()
	var out []models.OutboxEvent
	for _, e := range f.outbox(t) {
		if e.Topic == events.TopicFollows {
			out = append(out, e)
		}
	}
	return out
}

func (f *fixture) makePrivate(t *testing.T, id uuid.UUID, private bool) {
	t.Helper()
	if _, err := f.users.UpdateProfile(context.Background(), id, ProfileUpdate{IsPrivate: &private}); err != nil {
		t.Fatal(err)
	}
}

func TestFollowPublicAndPrivate(t *testing.T) {
	f := newFixture(t)
	follows := NewFollowService(f.store)
	ctx := context.Background()
	ana := f.register(t, "ana@example.com", "Ana").User.ID
	bob := f.register(t, "bob@example.com", "Bob").User.ID
	cat := f.register(t, "cat@example.com", "Cat").User.ID
	f.makePrivate(t, cat, true)

	cases := []struct {
		name               string
		follower, followee uuid.UUID
		wantStatus         string
		wantErr            error
	}{
		{"a public profile is followed at once", ana, bob, models.FollowAccepted, nil},
		{"following again keeps the follow", ana, bob, models.FollowAccepted, nil},
		{"a private profile gets a request", ana, cat, models.FollowPending, nil},
		{"requesting again keeps the request", ana, cat, models.FollowPending, nil},
		{"nobody follows themselves", ana, ana, "", ErrCannotFollowSelf},
		{"an unknown profile cannot be followed", ana, uuid.Must(uuid.NewV7()), "", ErrUserNotFound},
		{"a deleted follower is an invalid token", uuid.Must(uuid.NewV7()), bob, "", ErrInvalidToken},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := follows.Follow(ctx, tc.follower, tc.followee)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if err != nil {
				return
			}
			if got.Status != tc.wantStatus || (got.Status == models.FollowAccepted) != (got.AcceptedAt != nil) {
				t.Errorf("follow = %+v, want status %s", got, tc.wantStatus)
			}
		})
	}

	evs := f.followEvents(t)
	if got := eventTypes(evs); !sameStrings(got, []string{events.TypeFollowCreated, events.TypeFollowCreated}) {
		t.Fatalf("follow events = %v, want two follow.created", got)
	}
	var env struct {
		Type string            `json:"type"`
		Data events.FollowData `json:"data"`
	}
	if err := json.Unmarshal(evs[1].Payload, &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.FollowerID != ana || env.Data.FolloweeID != cat || env.Data.Status != models.FollowPending || evs[1].Key != env.Data.ID.String() {
		t.Errorf("event = %+v key %s", env, evs[1].Key)
	}
}

func TestFollowRequests(t *testing.T) {
	f := newFixture(t)
	follows := NewFollowService(f.store)
	ctx := context.Background()
	ana := f.register(t, "ana@example.com", "Ana").User.ID
	bob := f.register(t, "bob@example.com", "Bob").User.ID
	cat := f.register(t, "cat@example.com", "Cat").User.ID
	f.makePrivate(t, cat, true)

	for _, who := range []uuid.UUID{ana, bob} {
		if _, err := follows.Follow(ctx, who, cat); err != nil {
			t.Fatal(err)
		}
	}
	reqs, total, err := follows.Requests(ctx, cat, repositories.FollowFilter{Sort: "name", Page: 1, PerPage: 10})
	if err != nil || total != 2 || reqs[0].User.Name != "Ana" || reqs[1].User.Name != "Bob" {
		t.Fatalf("requests = %+v total %d err %v", reqs, total, err)
	}

	// Cat cannot accept a request nobody sent, nor remove a follower that is
	// still only a request.
	if _, err := follows.AcceptRequest(ctx, ana, cat); !errors.Is(err, ErrFollowNotFound) {
		t.Errorf("accept unsent request err = %v", err)
	}
	if err := follows.RemoveFollower(ctx, cat, ana); !errors.Is(err, ErrFollowNotFound) {
		t.Errorf("remove pending follower err = %v", err)
	}

	accepted, err := follows.AcceptRequest(ctx, cat, ana)
	if err != nil || accepted.Status != models.FollowAccepted || accepted.AcceptedAt == nil {
		t.Fatalf("accept = %+v, %v", accepted, err)
	}
	if _, err := follows.AcceptRequest(ctx, cat, ana); !errors.Is(err, ErrFollowNotFound) {
		t.Errorf("accepting twice err = %v", err)
	}
	if err := follows.DeclineRequest(ctx, cat, bob); err != nil {
		t.Fatal(err)
	}
	if err := follows.DeclineRequest(ctx, cat, bob); !errors.Is(err, ErrFollowNotFound) {
		t.Errorf("declining twice err = %v", err)
	}

	if _, total, _ := follows.Requests(ctx, cat, repositories.FollowFilter{Sort: "-date", Page: 1, PerPage: 10}); total != 0 {
		t.Errorf("requests left = %d", total)
	}
	followers, total, err := follows.Followers(ctx, Viewer{ID: cat, Role: models.RoleMember}, cat, repositories.FollowFilter{Sort: "-date", Page: 1, PerPage: 10})
	if err != nil || total != 1 || followers[0].User.ID != ana || !followers[0].At.Equal(*accepted.AcceptedAt) {
		t.Errorf("followers = %+v total %d err %v", followers, total, err)
	}

	if err := follows.RemoveFollower(ctx, cat, ana); err != nil {
		t.Fatal(err)
	}
	want := []string{
		events.TypeFollowCreated, events.TypeFollowCreated, // two requests
		events.TypeFollowAccepted, events.TypeFollowDeleted, // accept Ana, decline Bob
		events.TypeFollowDeleted, // remove Ana
	}
	if got := eventTypes(f.followEvents(t)); !sameStrings(got, want) {
		t.Errorf("follow events = %v, want %v", got, want)
	}
}

func TestUnfollow(t *testing.T) {
	f := newFixture(t)
	follows := NewFollowService(f.store)
	ctx := context.Background()
	ana := f.register(t, "ana@example.com", "Ana").User.ID
	bob := f.register(t, "bob@example.com", "Bob").User.ID

	if _, err := follows.Follow(ctx, ana, bob); err != nil {
		t.Fatal(err)
	}
	if err := follows.Unfollow(ctx, ana, bob); err != nil {
		t.Fatal(err)
	}
	if err := follows.Unfollow(ctx, ana, bob); err != nil {
		t.Errorf("unfollowing twice err = %v", err)
	}
	if err := follows.Unfollow(ctx, ana, uuid.Must(uuid.NewV7())); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("unfollow unknown err = %v", err)
	}
	if got := eventTypes(f.followEvents(t)); !sameStrings(got, []string{events.TypeFollowCreated, events.TypeFollowDeleted}) {
		t.Errorf("follow events = %v", got)
	}
}

func TestGoingPublicAcceptsRequests(t *testing.T) {
	f := newFixture(t)
	follows := NewFollowService(f.store)
	ctx := context.Background()
	ana := f.register(t, "ana@example.com", "Ana").User.ID
	cat := f.register(t, "cat@example.com", "Cat").User.ID
	f.makePrivate(t, cat, true)
	if _, err := follows.Follow(ctx, ana, cat); err != nil {
		t.Fatal(err)
	}
	f.makePrivate(t, cat, false)

	p, err := follows.Profile(ctx, Viewer{ID: ana, Role: models.RoleMember}, cat)
	if err != nil || p.FollowStatus != FollowAccepted || p.Followers != 1 {
		t.Errorf("profile after going public = %+v, %v", p, err)
	}
	if got := eventTypes(f.followEvents(t)); !sameStrings(got, []string{events.TypeFollowCreated, events.TypeFollowAccepted}) {
		t.Errorf("follow events = %v", got)
	}
}

func TestProfileVisibilityByFollow(t *testing.T) {
	f := newFixture(t)
	follows := NewFollowService(f.store)
	ctx := context.Background()
	admin := f.admin(t, "admin@example.com").ID
	ana := f.register(t, "ana@example.com", "Ana").User.ID
	bob := f.register(t, "bob@example.com", "Bob").User.ID
	dan := f.register(t, "dan@example.com", "Dan").User.ID
	cat := f.register(t, "cat@example.com", "Cat").User.ID
	f.makePrivate(t, cat, true)
	for _, who := range []uuid.UUID{ana, bob} {
		if _, err := follows.Follow(ctx, who, cat); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := follows.AcceptRequest(ctx, cat, ana); err != nil {
		t.Fatal(err)
	}
	// Cat follows Dan, so Cat's following list has one entry.
	if _, err := follows.Follow(ctx, cat, dan); err != nil {
		t.Fatal(err)
	}

	member := func(id uuid.UUID) Viewer { return Viewer{ID: id, Role: models.RoleMember} }
	cases := []struct {
		name         string
		viewer       Viewer
		wantFull     bool
		wantDetails  bool
		wantStatus   string
		wantListsErr error
	}{
		{"visitor", Viewer{}, false, false, "", ErrProfilePrivate},
		{"a stranger", member(dan), false, false, FollowNone, ErrProfilePrivate},
		{"a pending follower", member(bob), false, false, FollowPending, ErrProfilePrivate},
		{"an accepted follower", member(ana), false, true, FollowAccepted, nil},
		{"the owner", member(cat), true, true, "", nil},
		{"an administrator", Viewer{ID: admin, Role: models.RoleAdmin}, true, true, FollowNone, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := follows.Profile(ctx, tc.viewer, cat)
			if err != nil {
				t.Fatal(err)
			}
			if p.Full != tc.wantFull || p.Details != tc.wantDetails || p.FollowStatus != tc.wantStatus {
				t.Errorf("profile full=%v details=%v status=%q, want %v %v %q", p.Full, p.Details, p.FollowStatus, tc.wantFull, tc.wantDetails, tc.wantStatus)
			}
			if p.Followers != 1 || p.Following != 1 {
				t.Errorf("counts = %d followers, %d following, want 1 and 1", p.Followers, p.Following)
			}
			filter := repositories.FollowFilter{Sort: "-date", Page: 1, PerPage: 10}
			if _, _, err := follows.Followers(ctx, tc.viewer, cat, filter); !errors.Is(err, tc.wantListsErr) {
				t.Errorf("followers err = %v, want %v", err, tc.wantListsErr)
			}
			if _, _, err := follows.Following(ctx, tc.viewer, cat, filter); !errors.Is(err, tc.wantListsErr) {
				t.Errorf("following err = %v, want %v", err, tc.wantListsErr)
			}
		})
	}
}

func TestFollowListsPageAndSort(t *testing.T) {
	f := newFixture(t)
	follows := NewFollowService(f.store)
	ctx := context.Background()
	star := f.register(t, "star@example.com", "Star").User.ID
	for _, name := range []string{"Cleo", "abe", "Bea"} {
		id := f.register(t, name+"@example.com", name).User.ID
		if _, err := follows.Follow(ctx, id, star); err != nil {
			t.Fatal(err)
		}
	}
	names := func(entries []repositories.FollowEntry) []string {
		out := make([]string, len(entries))
		for i, e := range entries {
			out[i] = e.User.Name
		}
		return out
	}
	cases := []struct {
		sort     string
		page, pp int
		want     []string
	}{
		{"-date", 1, 10, []string{"Bea", "abe", "Cleo"}},
		{"date", 1, 10, []string{"Cleo", "abe", "Bea"}},
		{"name", 1, 2, []string{"abe", "Bea"}},
		{"name", 2, 2, []string{"Cleo"}},
		{"-name", 1, 10, []string{"Cleo", "Bea", "abe"}},
	}
	for _, tc := range cases {
		got, total, err := follows.Followers(ctx, Viewer{}, star, repositories.FollowFilter{Sort: tc.sort, Page: tc.page, PerPage: tc.pp})
		if err != nil || total != 3 || !sameStrings(names(got), tc.want) {
			t.Errorf("sort %s page %d = %v total %d err %v, want %v", tc.sort, tc.page, names(got), total, err, tc.want)
		}
	}
}

func TestDeletingAccountRemovesFollows(t *testing.T) {
	f := newFixture(t)
	follows := NewFollowService(f.store)
	ctx := context.Background()
	ana := f.register(t, "ana@example.com", "Ana").User.ID
	bob := f.register(t, "bob@example.com", "Bob").User.ID
	if _, err := follows.Follow(ctx, ana, bob); err != nil {
		t.Fatal(err)
	}
	if _, err := follows.Follow(ctx, bob, ana); err != nil {
		t.Fatal(err)
	}
	if err := f.users.Delete(ctx, ana); err != nil {
		t.Fatal(err)
	}
	p, err := follows.Profile(ctx, Viewer{}, bob)
	if err != nil || p.Followers != 0 || p.Following != 0 {
		t.Errorf("Bob after Ana was deleted = %+v, %v", p, err)
	}
}
