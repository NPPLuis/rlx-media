package events

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/auth/internal/models"
)

func TestEventsTopicAndKey(t *testing.T) {
	at := time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)
	user := &models.User{ID: uuid.Must(uuid.NewV7()), Name: "Ana", Role: models.RoleMember}
	follow := &models.Follow{
		ID:         uuid.Must(uuid.NewV7()),
		FollowerID: uuid.Must(uuid.NewV7()),
		FolloweeID: user.ID,
		Status:     models.FollowAccepted,
		CreatedAt:  at,
		AcceptedAt: &at,
	}
	build := func(f func() (*models.OutboxEvent, error)) *models.OutboxEvent {
		e, err := f()
		if err != nil {
			t.Fatal(err)
		}
		return e
	}

	cases := []struct {
		name      string
		event     *models.OutboxEvent
		wantTopic string
		wantKey   uuid.UUID
		wantType  string
	}{
		{"user updated", build(func() (*models.OutboxEvent, error) { return UserChanged(TypeUserUpdated, user, at) }), TopicUsers, user.ID, TypeUserUpdated},
		{"user deleted", build(func() (*models.OutboxEvent, error) { return UserDeleted(user.ID, at) }), TopicUsers, user.ID, TypeUserDeleted},
		{"follow created", build(func() (*models.OutboxEvent, error) { return FollowChanged(TypeFollowCreated, follow, at) }), TopicFollows, follow.ID, TypeFollowCreated},
		{"follow deleted", build(func() (*models.OutboxEvent, error) { return FollowChanged(TypeFollowDeleted, follow, at) }), TopicFollows, follow.ID, TypeFollowDeleted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := tc.event
			if e.Topic != tc.wantTopic || e.Key != tc.wantKey.String() || e.Type != tc.wantType {
				t.Errorf("topic %s key %s type %s", e.Topic, e.Key, e.Type)
			}
			var env struct {
				ID         uuid.UUID       `json:"id"`
				Type       string          `json:"type"`
				OccurredAt time.Time       `json:"occurred_at"`
				Data       json.RawMessage `json:"data"`
			}
			if err := json.Unmarshal(e.Payload, &env); err != nil {
				t.Fatal(err)
			}
			if env.ID != e.ID || env.Type != tc.wantType || !env.OccurredAt.Equal(at) || len(env.Data) == 0 {
				t.Errorf("envelope = %+v", env)
			}
		})
	}

	var env struct{ Data FollowData }
	e := build(func() (*models.OutboxEvent, error) { return FollowChanged(TypeFollowAccepted, follow, at) })
	if err := json.Unmarshal(e.Payload, &env); err != nil {
		t.Fatal(err)
	}
	if env.Data.FollowerID != follow.FollowerID || env.Data.FolloweeID != user.ID || env.Data.Status != models.FollowAccepted || env.Data.AcceptedAt == nil {
		t.Errorf("follow data = %+v", env.Data)
	}
}
