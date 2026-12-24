package services

import (
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// The rules of stamps, rounds, days and undoing, on records alone, so they
// can be read and tested without a database.

// UndoWindow is how long after an action it can still be undone.
const UndoWindow = 2 * time.Minute

// addStamps adds n stamps one by one. A stamp that fills the round turns it
// into the reward the round promised and starts the next one under the
// program's current rules, so one action can fill several rounds. It returns
// the titles of the rewards earned.
func addStamps(card *models.Card, program *models.Program, n int) []string {
	var earned []string
	for range n {
		card.Stamps++
		if card.Stamps >= card.RoundStampsRequired {
			earned = append(earned, card.RoundReward)
			startRound(card, program)
		}
	}
	card.Visits++
	return earned
}

// startRound gives the card an empty round under the program's current rules.
func startRound(card *models.Card, program *models.Program) {
	card.Stamps = 0
	card.RoundStampsRequired = program.StampsRequired
	card.RoundReward = program.Reward
}

// restore puts the card back to how it was before event.
func restore(card *models.Card, event *models.CardEvent, program *models.Program) {
	card.Stamps = event.PrevStamps
	card.RoundStampsRequired = event.PrevRoundStampsRequired
	card.RoundReward = event.PrevRoundReward
	card.Visits = event.PrevVisits
	if card.Stamps == 0 {
		// A card without stamps always follows the program, which may have
		// changed since the event.
		startRound(card, program)
	}
}

// checkUndo says whether event can be undone at now. latest is the card's
// most recent event that was not undone.
func checkUndo(event *models.CardEvent, latest uuid.UUID, now time.Time) error {
	switch {
	case event.UndoneAt != nil:
		return ErrAlreadyUndone
	case now.Sub(event.CreatedAt) > UndoWindow:
		return ErrUndoExpired
	case event.ID != latest:
		return ErrNotLatest
	}
	return nil
}

// longestDay is longer than any calendar day, which can have 25 hours when
// the clocks go back and more where a country changes its time zone.
const longestDay = 48 * time.Hour

// stampsToday adds up the stamps given on now's calendar day in loc. It
// compares dates, not hours, so days with a clock change are counted right.
// The events must be stamps that were not undone.
func stampsToday(stamps []models.CardEvent, now time.Time, loc *time.Location) int {
	year, month, day := now.In(loc).Date()
	total := 0
	for _, e := range stamps {
		if y, m, d := e.CreatedAt.In(loc).Date(); y == year && m == month && d == day {
			total += e.Count
		}
	}
	return total
}
