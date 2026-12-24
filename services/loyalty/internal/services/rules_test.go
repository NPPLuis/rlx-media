package services

import (
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

func TestAddStamps(t *testing.T) {
	coffee := models.Program{StampsRequired: 8, Reward: "Free coffee"}
	cake := models.Program{StampsRequired: 3, Reward: "Free cake"}
	tests := []struct {
		name     string
		stamps   int
		program  models.Program // the current rules; the round started under coffee
		add      int
		want     int
		required int // of the round the card ends in
		earned   []string
	}{
		{"below the threshold", 2, coffee, 1, 3, 8, nil},
		{"to one before the threshold", 2, coffee, 5, 7, 8, nil},
		{"exactly the threshold", 7, coffee, 1, 0, 8, []string{"Free coffee"}},
		{"past the threshold", 6, coffee, 5, 3, 8, []string{"Free coffee"}},
		{"new rules do not touch the round", 5, cake, 2, 7, 8, nil},
		{"new rules from the next round", 7, cake, 2, 1, 3, []string{"Free coffee"}},
		{"several rounds in one action", 7, cake, 10, 0, 3, []string{"Free coffee", "Free cake", "Free cake", "Free cake"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card := &models.Card{Stamps: tt.stamps, RoundStampsRequired: 8, RoundReward: "Free coffee", Visits: 4}
			earned := addStamps(card, &tt.program, tt.add)
			if card.Stamps != tt.want || card.RoundStampsRequired != tt.required {
				t.Errorf("card has %d of %d stamps, want %d of %d", card.Stamps, card.RoundStampsRequired, tt.want, tt.required)
			}
			if !slices.Equal(earned, tt.earned) {
				t.Errorf("earned %q, want %q", earned, tt.earned)
			}
			if card.Visits != 5 {
				t.Errorf("visits = %d, want 5: one action is one visit", card.Visits)
			}
		})
	}
}

func TestRestore(t *testing.T) {
	now := models.Program{StampsRequired: 5, Reward: "Free cake"}
	tests := []struct {
		name     string
		before   models.CardEvent
		stamps   int
		required int
		reward   string
	}{
		{
			"a round in progress comes back as it was promised",
			models.CardEvent{PrevStamps: 7, PrevRoundStampsRequired: 8, PrevRoundReward: "Free coffee", PrevVisits: 3},
			7, 8, "Free coffee",
		},
		{
			"an empty round follows the program as it is now",
			models.CardEvent{PrevStamps: 0, PrevRoundStampsRequired: 8, PrevRoundReward: "Free coffee", PrevVisits: 3},
			0, 5, "Free cake",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			card := &models.Card{Stamps: 2, RoundStampsRequired: 5, RoundReward: "Free cake", Visits: 4}
			restore(card, &tt.before, &now)
			if card.Stamps != tt.stamps || card.RoundStampsRequired != tt.required || card.RoundReward != tt.reward || card.Visits != 3 {
				t.Fatalf("card = %+v", card)
			}
		})
	}
}

func TestCheckUndo(t *testing.T) {
	at := time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)
	id, other := uuid.New(), uuid.New()
	undone := at.Add(time.Second)
	tests := []struct {
		name     string
		undoneAt *time.Time
		latest   uuid.UUID
		after    time.Duration
		want     error
	}{
		{"at once", nil, id, 0, nil},
		{"at the last moment", nil, id, UndoWindow, nil},
		{"too late", nil, id, UndoWindow + time.Microsecond, ErrUndoExpired},
		{"not the latest", nil, other, time.Second, ErrNotLatest},
		{"twice", &undone, other, time.Second, ErrAlreadyUndone},
		{"twice, too late", &undone, other, time.Hour, ErrAlreadyUndone},
		{"not the latest, too late", nil, other, time.Hour, ErrUndoExpired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := &models.CardEvent{ID: id, CreatedAt: at, UndoneAt: tt.undoneAt}
			if err := checkUndo(event, tt.latest, at.Add(tt.after)); err != tt.want {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestStampsToday(t *testing.T) {
	bucharest, err := time.LoadLocation("Europe/Bucharest")
	if err != nil {
		t.Fatal(err)
	}
	local := func(year int, month time.Month, day, hour, minute int) time.Time {
		return time.Date(year, month, day, hour, minute, 0, 0, bucharest)
	}
	tests := []struct {
		name  string
		stamp time.Time
		now   time.Time
		same  bool
	}{
		{"a minute later", local(2026, 11, 4, 12, 0), local(2026, 11, 4, 12, 1), true},
		{"first and last minute of a day", local(2026, 11, 4, 0, 0), local(2026, 11, 4, 23, 59), true},
		{"across midnight", local(2026, 11, 4, 23, 59), local(2026, 11, 5, 0, 0), false},
		// Midnight in Bucharest is still the evening before in UTC.
		{"one UTC day, two local days", local(2026, 11, 5, 1, 30), local(2026, 11, 5, 23, 0).AddDate(0, 0, -1), false},
		{"two UTC days, one local day", local(2026, 11, 5, 1, 30), local(2026, 11, 5, 3, 0), true},
		// The clocks go back on 25 October 2026: the day has 25 hours.
		{"25 hour day, first to last minute", local(2026, 10, 25, 0, 0), local(2026, 10, 25, 23, 59), true},
		{"after the 25 hour day", local(2026, 10, 25, 23, 59), local(2026, 10, 26, 0, 0), false},
		// The clocks go forward on 28 March 2027: the day has 23 hours.
		{"23 hour day, first to last minute", local(2027, 3, 28, 0, 0), local(2027, 3, 28, 23, 59), true},
		{"24 hours before, across the change", local(2027, 3, 28, 0, 30), local(2027, 3, 29, 0, 30), false},
		{"same date a year before", local(2025, 11, 4, 12, 0), local(2026, 11, 4, 12, 0), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := 0
			if tt.same {
				want = 3
			}
			// Times come out of the database in UTC.
			stamps := []models.CardEvent{{Count: 3, CreatedAt: tt.stamp.UTC()}}
			if got := stampsToday(stamps, tt.now.UTC(), bucharest); got != want {
				t.Fatalf("stamps today = %d, want %d", got, want)
			}
		})
	}
	if d := local(2026, 10, 26, 0, 0).Sub(local(2026, 10, 25, 0, 0)); d != 25*time.Hour || d >= longestDay {
		t.Fatalf("25 October 2026 has %s", d)
	}
}
