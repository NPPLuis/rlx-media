package services

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/apple"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/google"
)

// fakeGoogle is a Google Wallet that keeps what it is sent.
type fakeGoogle struct {
	mu       sync.Mutex
	programs map[string]google.Program
	cards    map[string]google.Card
	deleted  []string
	// calls lists what was sent, in order: "program", "card", "card!" for one
	// with a notification, and "delete".
	calls []string
	// refuse answers a call with an error instead, and during runs in the
	// middle of one. Both get the call and may be nil.
	refuse func(call string) error
	during func(call string)
}

func newFakeGoogle() *fakeGoogle {
	return &fakeGoogle{programs: map[string]google.Program{}, cards: map[string]google.Card{}}
}

func (f *fakeGoogle) call(name string, then func()) error {
	if f.during != nil {
		f.during(name)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, name)
	if f.refuse != nil {
		if err := f.refuse(name); err != nil {
			return err
		}
	}
	then()
	return nil
}

func (f *fakeGoogle) PutProgram(_ context.Context, p google.Program) error {
	return f.call("program", func() { f.programs[p.ID] = p })
}

func (f *fakeGoogle) PutCard(_ context.Context, c google.Card, notify bool) error {
	name := "card"
	if notify {
		name = "card!"
	}
	return f.call(name, func() { f.cards[c.ID] = c })
}

func (f *fakeGoogle) DeleteCard(_ context.Context, cardID, _ string) error {
	return f.call("delete", func() {
		delete(f.cards, cardID)
		f.deleted = append(f.deleted, cardID)
	})
}

func (f *fakeGoogle) SaveURL(cardID, programID string) (string, error) {
	return fmt.Sprintf("https://pay.example/%s/%s", programID, cardID), nil
}

// took returns the calls since the last time and forgets them.
func (f *fakeGoogle) took() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	calls := f.calls
	f.calls = nil
	return calls
}

func TestAnnounces(t *testing.T) {
	ids := make([]uuid.UUID, 5)
	for i := range ids {
		ids[i] = uuid.Must(uuid.NewV7())
		time.Sleep(time.Millisecond)
	}
	now := time.Now()
	event := func(i int, kind string, undone bool) models.CardEvent {
		e := models.CardEvent{ID: ids[i], Type: kind}
		if undone {
			e.UndoneAt = &now
		}
		return e
	}
	reward := func(i int) models.CardReward { return models.CardReward{EarnedEventID: ids[i]} }
	for _, tt := range []struct {
		name    string
		newest  models.CardEvent
		rewards []models.CardReward
		claim   *uuid.UUID
		want    bool
	}{
		{"a reward was just earned", event(2, "stamp", false), []models.CardReward{reward(2)}, nil, true},
		{"and another stamp came before the phone asked", event(3, "stamp", false), []models.CardReward{reward(2)}, nil, true},
		{"a second one, after the first was given", event(3, "stamp", false), []models.CardReward{reward(3)}, &ids[1], true},
		{"no rewards", event(2, "stamp", false), nil, nil, false},
		{"one of two was given", event(3, "claim", false), []models.CardReward{reward(2)}, &ids[3], false},
		{"a stamp after one of two was given", event(4, "stamp", false), []models.CardReward{reward(2)}, &ids[3], false},
		{"giving it was undone", event(3, "claim", true), []models.CardReward{reward(2)}, nil, false},
		{"the stamp of another reward was undone", event(3, "stamp", true), []models.CardReward{reward(2)}, nil, false},
	} {
		if got := announces(tt.newest, tt.rewards, tt.claim); got != tt.want {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestBackoff(t *testing.T) {
	for attempts, want := range map[int]time.Duration{
		1: 5 * time.Second, 2: 10 * time.Second, 3: 20 * time.Second, 10: 2560 * time.Second, 11: time.Hour, 1000: time.Hour,
	} {
		if got := backoff(attempts); got != want {
			t.Errorf("after %d attempts: %s, want %s", attempts, got, want)
		}
	}
}

// fakeApple is an Apple Wallet that keeps the cards it signs and the
// notifications it sends.
type fakeApple struct {
	mu     sync.Mutex
	last   apple.Card
	pushed []string
	refuse func(pushToken string) error
}

const testPassType = "pass.com.example.cards"

func newFakeApple() *fakeApple { return &fakeApple{} }

func (f *fakeApple) PassType() string   { return testPassType }
func (f *fakeApple) Expires() time.Time { return time.Date(2027, 11, 4, 0, 0, 0, 0, time.UTC) }

func (f *fakeApple) Pass(card apple.Card) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.last = card
	return []byte("pass " + card.Serial), nil
}

func (f *fakeApple) Push(_ context.Context, pushToken string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pushed = append(f.pushed, pushToken)
	if f.refuse != nil {
		return f.refuse(pushToken)
	}
	return nil
}

func (f *fakeApple) took() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	pushed := f.pushed
	f.pushed = nil
	return pushed
}

func TestRewardList(t *testing.T) {
	list := func(titles ...string) string {
		rewards := make([]models.CardReward, len(titles))
		for i, title := range titles {
			rewards[i].Title = title
		}
		return rewardList(rewards)
	}
	for want, got := range map[string]string{
		"":                     list(),
		"O cafea":              list("O cafea"),
		"O cafea × 2, Un ceai": list("O cafea", "Un ceai", "O cafea"),
		"Un ceai, O cafea":     list("Un ceai", "O cafea"),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}

// The text of a brand becomes part of a format that Apple fills in.
func TestPercentSignsInTheRewardMessage(t *testing.T) {
	p := models.Program{Locale: "ro", Texts: models.Texts{RewardMessage: "Ai 10% reducere, 100%"}}
	card := NewAddresses("").appleCard(&walletCard{card: models.Card{Code: "K7P4QX2M"}, program: p}, true)
	if got := card.Back[0].Change; got != "Ai 10％ reducere, 100％: %@" {
		t.Fatalf("change = %q", got)
	}
}
