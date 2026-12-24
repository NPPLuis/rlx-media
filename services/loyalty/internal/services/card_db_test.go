package services

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

func TestStampPastTheThreshold(t *testing.T) {
	f := newFixture(t)
	ana, p := f.shop(t, nil)
	card, _ := f.join(t, p, "Maria")

	r := f.stamp(t, ana, card, 6)
	wantRound(t, r.Card, 6, 8, "Free coffee")
	if r.Event.Event.Count != 6 || r.Event.Event.ActorID != ana.ID || len(r.Event.Rewards) != 0 || r.Card.RemainingToday != nil {
		t.Fatalf("result = %+v", r)
	}

	// Two of the five fill the round, three start the next one.
	r = f.stamp(t, ana, card, 5)
	wantRound(t, r.Card, 3, 8, "Free coffee", "Free coffee")
	if len(r.Event.Rewards) != 1 || r.Event.Rewards[0].Title != "Free coffee" {
		t.Fatalf("event rewards = %+v", r.Event.Rewards)
	}

	// An unused reward does not stop the stamps; rewards add up.
	r = f.stamp(t, ana, card, 5)
	wantRound(t, r.Card, 0, 8, "Free coffee", "Free coffee", "Free coffee")
	if row := f.row(t, card.ID); row.Visits != 3 || row.Revision != 4 || row.Stamps != 0 {
		t.Fatalf("row = %+v", row)
	}
}

func TestSeveralRewardsInOneAction(t *testing.T) {
	f := newFixture(t)
	ana, p := f.shop(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	card, _ := f.join(t, p, "Maria")
	r := f.stamp(t, ana, card, 10)
	wantRound(t, r.Card, 1, 3, "Free coffee", "Free coffee", "Free coffee", "Free coffee")
	if len(r.Event.Rewards) != 3 {
		t.Fatalf("event rewards = %+v", r.Event.Rewards)
	}
	r = f.undo(t, ana, card, r.Event.Event.ID)
	wantRound(t, r.Card, 0, 3, "Free coffee")
	if n := f.count(t, &models.CardReward{}, "card_id = ?", card.ID); n != 0 {
		t.Fatalf("%d rewards are left after undoing", n)
	}
}

// A change of the program in the middle of a round keeps what the customer
// was promised, and undoing stamps given across the change does too.
func TestChangeInTheMiddleOfARound(t *testing.T) {
	f := newFixture(t)
	ana, p := f.shop(t, nil)
	middle, _ := f.join(t, p, "Maria")
	empty, _ := f.join(t, p, "Ioana")
	f.stamp(t, ana, middle, 5)
	before := f.row(t, empty.ID)

	f.clock.advance(time.Hour)
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired, in.Reward = 3, "Free cake" })

	row := f.row(t, empty.ID)
	if row.RoundStampsRequired != 3 || row.RoundReward != "Free cake" || row.Revision != before.Revision+1 {
		t.Fatalf("a card without stamps did not take the new rules: %+v", row)
	}
	if !row.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatal("saving the program made an unused card look used")
	}
	if row := f.row(t, middle.ID); row.Stamps != 5 || row.RoundStampsRequired != 8 || row.RoundReward != "Free coffee" || row.Revision != 2 {
		t.Fatalf("a card in the middle of a round changed: %+v", row)
	}

	r := f.stamp(t, ana, middle, 2)
	wantRound(t, r.Card, 7, 8, "Free coffee")
	// The eighth stamp earns the promised coffee, the ninth starts a cake.
	r = f.stamp(t, ana, middle, 2)
	wantRound(t, r.Card, 1, 3, "Free cake", "Free coffee")

	r = f.undo(t, ana, middle, r.Event.Event.ID)
	wantRound(t, r.Card, 7, 8, "Free coffee")
	if row := f.row(t, middle.ID); row.Visits != 2 {
		t.Fatalf("visits = %d after undoing the third", row.Visits)
	}
}

// Undoing the first stamp of a round leaves an empty card, and an empty card
// always follows the program as it is.
func TestUndoToAnEmptyRoundAfterAChange(t *testing.T) {
	f := newFixture(t)
	ana, p := f.shop(t, nil)
	card, _ := f.join(t, p, "Maria")
	first := f.stamp(t, ana, card, 1)
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired, in.Reward = 5, "Free cake" })

	r := f.undo(t, ana, card, first.Event.Event.ID)
	wantRound(t, r.Card, 0, 5, "Free cake")

	// The same for a claim made while the card was empty.
	f.stamp(t, ana, card, 5)
	given := f.claim(t, ana, card)
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired, in.Reward = 4, "Free tea" })
	r = f.undo(t, ana, card, given.Event.Event.ID)
	wantRound(t, r.Card, 0, 4, "Free tea", "Free cake")
}

func TestDailyLimit(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	bucharest, err := time.LoadLocation("Europe/Bucharest")
	if err != nil {
		t.Fatal(err)
	}
	ana, p := f.shop(t, func(in *ProgramInput) { in.DailyLimit = intPtr(1) })
	try := func(card *models.Card, count int) error {
		_, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, uuid.New(), count)
		return err
	}
	remaining := func(card *models.Card) int {
		t.Helper()
		d, err := f.cards.Get(ctx, ana, p.BrandID, card.Code)
		if err != nil || d.RemainingToday == nil {
			t.Fatalf("get card: %+v, %v", d, err)
		}
		return *d.RemainingToday
	}

	for _, tt := range []struct {
		name            string
		evening, minute time.Time // the last moment of a day and the first of the next
	}{
		{"an ordinary night", time.Date(2026, 11, 4, 23, 59, 59, 0, bucharest), time.Date(2026, 11, 5, 0, 0, 0, 0, bucharest)},
		// The clocks go back at four on 25 October 2026.
		{"after a day of 25 hours", time.Date(2026, 10, 25, 23, 59, 59, 0, bucharest), time.Date(2026, 10, 26, 0, 0, 0, 0, bucharest)},
		// They go forward at three on 28 March 2027.
		{"after a day of 23 hours", time.Date(2027, 3, 28, 23, 59, 59, 0, bucharest), time.Date(2027, 3, 29, 0, 0, 0, 0, bucharest)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			year, month, day := tt.evening.Date()
			f.clock.set(time.Date(year, month, day, 0, 0, 0, 0, bucharest))
			card, _ := f.join(t, p, "Maria")
			if n := remaining(card); n != 1 {
				t.Fatalf("remaining = %d before the first stamp", n)
			}
			if err := try(card, 2); !errors.Is(err, ErrDailyLimit) {
				t.Fatalf("two stamps under a limit of one: %v", err)
			}
			f.stamp(t, ana, card, 1)
			f.clock.set(tt.evening)
			wantErr(t, try(card, 1), ErrDailyLimit)
			if n := remaining(card); n != 0 {
				t.Fatalf("remaining = %d in the evening", n)
			}
			f.clock.set(tt.minute)
			if n := remaining(card); n != 1 {
				t.Fatalf("remaining = %d after midnight", n)
			}
			f.stamp(t, ana, card, 1)
			wantErr(t, try(card, 1), ErrDailyLimit)
		})
	}

	t.Run("a request over the limit adds nothing", func(t *testing.T) {
		f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.DailyLimit = intPtr(3) })
		card, _ := f.join(t, p, "Maria")
		f.stamp(t, ana, card, 2)
		wantErr(t, try(card, 2), ErrDailyLimit)
		if row := f.row(t, card.ID); row.Stamps != 2 {
			t.Fatalf("stamps = %d", row.Stamps)
		}
		f.stamp(t, ana, card, 1)
		wantErr(t, try(card, 1), ErrDailyLimit)
		// Lowering the limit below today's stamps leaves none, not less.
		f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.DailyLimit = intPtr(1) })
		if n := remaining(card); n != 0 {
			t.Fatalf("remaining = %d", n)
		}
	})

	t.Run("undone stamps and claims do not count", func(t *testing.T) {
		f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.DailyLimit, in.StampsRequired = intPtr(3), 3 })
		card, _ := f.join(t, p, "Maria")
		r := f.stamp(t, ana, card, 3)
		wantErr(t, try(card, 1), ErrDailyLimit)
		f.undo(t, ana, card, r.Event.Event.ID)
		if n := remaining(card); n != 3 {
			t.Fatalf("remaining = %d after undoing", n)
		}
		f.stamp(t, ana, card, 3)
		if r := f.claim(t, ana, card); *r.Card.RemainingToday != 0 {
			t.Fatalf("remaining = %d after a claim", *r.Card.RemainingToday)
		}
	})
}

func TestStampsAtTheSameTime(t *testing.T) {
	const people = 6
	together := func(do func(i int) error) []error {
		errs := make([]error, people)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range people {
			wg.Go(func() {
				<-start
				errs[i] = do(i)
			})
		}
		close(start)
		wg.Wait()
		return errs
	}

	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.DailyLimit = intPtr(1) })

	t.Run("one a day gives one stamp", func(t *testing.T) {
		card, _ := f.join(t, p, "Maria")
		done, refused := 0, 0
		for _, err := range together(func(int) error {
			_, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, uuid.New(), 1)
			return err
		}) {
			switch {
			case err == nil:
				done++
			case errors.Is(err, ErrDailyLimit):
				refused++
			default:
				t.Fatal(err)
			}
		}
		if row := f.row(t, card.ID); done != 1 || refused != people-1 || row.Stamps != 1 {
			t.Fatalf("%d done, %d refused, %d stamps", done, refused, row.Stamps)
		}
	})

	t.Run("the same key gives one stamp", func(t *testing.T) {
		card, _ := f.join(t, p, "Maria")
		key := uuid.New()
		var mu sync.Mutex
		events := map[uuid.UUID]bool{}
		for _, err := range together(func(int) error {
			r, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, key, 1)
			if err == nil {
				mu.Lock()
				events[r.Event.Event.ID] = true
				mu.Unlock()
			}
			return err
		}) {
			if err != nil {
				t.Fatal(err)
			}
		}
		if row := f.row(t, card.ID); len(events) != 1 || row.Stamps != 1 || row.Revision != 2 {
			t.Fatalf("%d events, row = %+v", len(events), row)
		}
	})

	t.Run("without a limit every stamp counts", func(t *testing.T) {
		f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired = 5 })
		card, _ := f.join(t, p, "Maria")
		for _, err := range together(func(int) error {
			_, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, uuid.New(), 2)
			return err
		}) {
			if err != nil {
				t.Fatal(err)
			}
		}
		d, err := f.cards.Get(ctx, ana, p.BrandID, card.Code)
		if err != nil {
			t.Fatal(err)
		}
		// Twelve stamps: two rounds of five and two more.
		wantRound(t, d.CardState, 2, 5, "Free coffee", "Free coffee", "Free coffee")
		if d.Card.Visits != people || len(d.Events) != people {
			t.Fatalf("visits = %d, events = %d", d.Card.Visits, len(d.Events))
		}
	})

	t.Run("a reward is given once", func(t *testing.T) {
		card, _ := f.join(t, p, "Maria")
		f.stamp(t, ana, card, 5)
		done := 0
		for _, err := range together(func(int) error {
			_, err := f.cards.Claim(ctx, ana, p.BrandID, card.Code, uuid.New(), nil)
			return err
		}) {
			if err == nil {
				done++
			} else if !errors.Is(err, ErrNoReward) {
				t.Fatal(err)
			}
		}
		if done != 1 {
			t.Fatalf("the reward was given %d times", done)
		}
	})
}

// Saving the program while cards are stamped must neither fail nor leave a
// card without stamps on rules the program no longer has.
func TestSavingWhileStamping(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	cards := make([]*models.Card, 4)
	for i := range cards {
		cards[i], _ = f.join(t, p, fmt.Sprintf("Maria %c", 'A'+i))
	}

	var wg sync.WaitGroup
	errs := make(chan error, 200)
	for _, card := range cards {
		wg.Go(func() {
			for range 12 {
				r, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, uuid.New(), 1)
				if err == nil {
					_, err = f.cards.Undo(ctx, ana, p.BrandID, r.Event.Event.ID)
				}
				if err != nil {
					errs <- err
				}
			}
		})
	}
	wg.Go(func() {
		for i := range 12 {
			in := coffee()
			in.Version, in.StampsRequired = i+1, 3+i%6
			if _, _, err := f.programs.Save(ctx, ana, p.BrandID, in); err != nil {
				errs <- err
			}
		}
	})
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	last, err := f.store.Programs.FindByBrand(ctx, p.BrandID)
	if err != nil {
		t.Fatal(err)
	}
	for _, card := range cards {
		if row := f.row(t, card.ID); row.Stamps != 0 || row.RoundStampsRequired != last.StampsRequired {
			t.Errorf("empty card has %d stamps in a round of %d, the program has %d", row.Stamps, row.RoundStampsRequired, last.StampsRequired)
		}
	}
}

// An action that starts while the program is being saved waits for the save
// and then follows the new rules. Without that wait it could leave a card
// without stamps on the old ones, after the save has looked for such cards.
func TestActionsDuringASave(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	almost, _ := f.join(t, p, "Maria")
	f.stamp(t, ana, almost, 7)
	started, _ := f.join(t, p, "Ioana")
	first := f.stamp(t, ana, started, 1)

	actions := map[string]func() (models.Card, error){
		"the stamp that ends a round": func() (models.Card, error) {
			r, err := f.cards.Stamp(ctx, ana, p.BrandID, almost.Code, uuid.New(), 1)
			if err != nil {
				return models.Card{}, err
			}
			return r.Card.Card, nil
		},
		"undoing the first stamp": func() (models.Card, error) {
			r, err := f.cards.Undo(ctx, ana, p.BrandID, first.Event.Event.ID)
			if err != nil {
				return models.Card{}, err
			}
			return r.Card.Card, nil
		},
		"a new card": func() (models.Card, error) {
			c, _, err := f.cards.Join(ctx, p.Slug, "Radu", netip.MustParseAddr("203.0.113.7"))
			if err != nil {
				return models.Card{}, err
			}
			return c.Card, nil
		},
	}
	type outcome struct {
		name string
		card models.Card
		err  error
	}
	done := make(chan outcome, len(actions))
	err := f.store.Transaction(ctx, func(tx *repositories.Store) error {
		program, err := tx.Programs.FindByBrandForUpdate(ctx, p.BrandID)
		if err != nil {
			return err
		}
		for name, act := range actions {
			go func() {
				card, err := act()
				done <- outcome{name, card, err}
			}()
		}
		if err := waitForLocks(f, len(actions), done); err != nil {
			return err
		}
		in := coffee()
		in.StampsRequired, in.Reward = 3, "Free cake"
		return f.programs.update(ctx, tx, program, in, f.clock.now())
	})
	if err != nil {
		t.Fatal(err)
	}
	for range actions {
		o := <-done
		if o.err != nil {
			t.Errorf("%s: %v", o.name, o.err)
			continue
		}
		if row := f.row(t, o.card.ID); row.Stamps != 0 || row.RoundStampsRequired != 3 || row.RoundReward != "Free cake" {
			t.Errorf("%s left a card with %d of %d stamps for %q", o.name, row.Stamps, row.RoundStampsRequired, row.RoundReward)
		}
	}
}

func TestIdempotency(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	card, _ := f.join(t, p, "Maria")
	other, _ := f.join(t, p, "Ioana")

	stampKey, claimKey := uuid.New(), uuid.New()
	first, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, stampKey, 7)
	if err != nil {
		t.Fatal(err)
	}
	again, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, stampKey, 7)
	if err != nil || again.Event.Event.ID != first.Event.Event.ID || len(again.Event.Rewards) != 2 {
		t.Fatalf("repeated stamp = %+v, %v", again, err)
	}
	wantRound(t, again.Card, 1, 3, "Free coffee", "Free coffee", "Free coffee")

	oldest, newest := first.Card.Rewards[0].ID, first.Card.Rewards[1].ID
	given, err := f.cards.Claim(ctx, ana, p.BrandID, card.Code, claimKey, nil)
	if err != nil || given.Event.Rewards[0].ID != oldest {
		t.Fatalf("claim = %+v, %v", given, err)
	}
	for _, reward := range []*uuid.UUID{nil, &oldest} {
		again, err := f.cards.Claim(ctx, ana, p.BrandID, card.Code, claimKey, reward)
		if err != nil || again.Event.Event.ID != given.Event.Event.ID || len(again.Card.Rewards) != 1 {
			t.Fatalf("repeated claim = %+v, %v", again, err)
		}
	}

	conflicts := map[string]func() error{
		"another count": func() error {
			_, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, stampKey, 1)
			return err
		},
		"a claim with the key of a stamp": func() error {
			_, err := f.cards.Claim(ctx, ana, p.BrandID, card.Code, stampKey, nil)
			return err
		},
		"a stamp with the key of a claim": func() error {
			_, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, claimKey, 1)
			return err
		},
		"another reward": func() error {
			_, err := f.cards.Claim(ctx, ana, p.BrandID, card.Code, claimKey, &newest)
			return err
		},
		"another card": func() error {
			_, err := f.cards.Stamp(ctx, ana, p.BrandID, other.Code, stampKey, 7)
			return err
		},
	}
	for name, try := range conflicts {
		if err := try(); !errors.Is(err, ErrIdempotencyConflict) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if row := f.row(t, other.ID); row.Stamps != 0 {
		t.Fatalf("the other card got %d stamps", row.Stamps)
	}

	// Repeating an action after it was undone shows that, and does not do it
	// again.
	f.undo(t, ana, card, given.Event.Event.ID)
	again, err = f.cards.Claim(ctx, ana, p.BrandID, card.Code, claimKey, nil)
	if err != nil || again.Event.Event.UndoneAt == nil || len(again.Event.Rewards) != 0 || len(again.Card.Rewards) != 2 {
		t.Fatalf("repeat after undoing = %+v, %v", again, err)
	}

	// A repeat is answered even when the action could not be done any more.
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired, in.Status = 3, models.StatusPaused })
	if again, err := f.cards.Stamp(ctx, ana, p.BrandID, card.Code, stampKey, 7); err != nil || again.Event.Event.ID != first.Event.Event.ID {
		t.Fatalf("repeat in a paused program = %+v, %v", again, err)
	}

	// Keys are compared within one brand.
	ben, q := f.shop(t, nil)
	theirs, _ := f.join(t, q, "Radu")
	if _, err := f.cards.Stamp(ctx, ben, q.BrandID, theirs.Code, stampKey, 1); err != nil {
		t.Fatalf("the same key in another brand: %v", err)
	}
}

func TestClaims(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	card, _ := f.join(t, p, "Maria")

	_, err := f.cards.Claim(ctx, ana, p.BrandID, card.Code, uuid.New(), nil)
	wantErr(t, err, ErrNoReward)

	f.stamp(t, ana, card, 3)
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired, in.Reward = 3, "Free cake" })
	f.stamp(t, ana, card, 3)
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired, in.Reward = 3, "Free tea" })
	r := f.stamp(t, ana, card, 4)
	// The third round had started under "Free tea": it was empty.
	wantRound(t, r.Card, 1, 3, "Free tea", "Free coffee", "Free cake", "Free tea")

	unknown := uuid.New()
	_, err = f.cards.Claim(ctx, ana, p.BrandID, card.Code, uuid.New(), &unknown)
	wantErr(t, err, ErrRewardNotFound)

	tea := r.Card.Rewards[2].ID
	picked, err := f.cards.Claim(ctx, ana, p.BrandID, card.Code, uuid.New(), &tea)
	if err != nil || picked.Event.Rewards[0].Title != "Free tea" || picked.Event.Event.Count != 1 {
		t.Fatalf("picked = %+v, %v", picked, err)
	}
	wantRound(t, picked.Card, 1, 3, "Free tea", "Free coffee", "Free cake")
	_, err = f.cards.Claim(ctx, ana, p.BrandID, card.Code, uuid.New(), &tea)
	wantErr(t, err, ErrRewardNotFound)

	// A paused program gives no stamps, but the rewards stay good.
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired, in.Status = 3, models.StatusPaused })
	_, err = f.cards.Stamp(ctx, ana, p.BrandID, card.Code, uuid.New(), 1)
	wantErr(t, err, ErrProgramNotActive)
	wantRound(t, f.claim(t, ana, card).Card, 1, 3, "Free tea", "Free cake")
	wantRound(t, f.claim(t, ana, card).Card, 1, 3, "Free tea")
	_, err = f.cards.Claim(ctx, ana, p.BrandID, card.Code, uuid.New(), nil)
	wantErr(t, err, ErrNoReward)
}

func TestUndo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	card, _ := f.join(t, p, "Maria")
	undo := func(id uuid.UUID) error {
		_, err := f.cards.Undo(ctx, ana, p.BrandID, id)
		return err
	}

	first := f.stamp(t, ana, card, 2)
	earned := f.stamp(t, ana, card, 2)
	given := f.claim(t, ana, card)
	wantRound(t, given.Card, 1, 3, "Free coffee")

	// Only the latest action, and only once.
	wantErr(t, undo(first.Event.Event.ID), ErrNotLatest)
	wantErr(t, undo(earned.Event.Event.ID), ErrNotLatest)
	r := f.undo(t, ana, card, given.Event.Event.ID)
	wantRound(t, r.Card, 1, 3, "Free coffee", "Free coffee")
	if r.Event.Event.UndoneAt == nil || r.Event.Event.ID != given.Event.Event.ID {
		t.Fatalf("event = %+v", r.Event)
	}
	wantErr(t, undo(given.Event.Event.ID), ErrAlreadyUndone)

	// The one before is now the latest. Undoing it takes its reward back.
	r = f.undo(t, ana, card, earned.Event.Event.ID)
	wantRound(t, r.Card, 2, 3, "Free coffee")
	if row := f.row(t, card.ID); row.Visits != 1 || row.Revision != 6 {
		t.Fatalf("row = %+v", row)
	}

	// Two minutes are allowed, not more.
	f.clock.advance(UndoWindow)
	late := f.stamp(t, ana, card, 1)
	f.clock.advance(UndoWindow)
	f.undo(t, ana, card, late.Event.Event.ID)
	wantErr(t, undo(first.Event.Event.ID), ErrUndoExpired)
	wantErr(t, undo(late.Event.Event.ID), ErrAlreadyUndone)
	late = f.stamp(t, ana, card, 1)
	f.clock.advance(UndoWindow + time.Second)
	wantErr(t, undo(late.Event.Event.ID), ErrUndoExpired)

	wantErr(t, undo(uuid.New()), ErrEventNotFound)

	// Pausing the program does not take the two minutes away, and undoing is
	// a use of the card.
	last := f.stamp(t, ana, card, 1)
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired, in.Status = 3, models.StatusPaused })
	f.clock.advance(time.Minute)
	f.undo(t, ana, card, last.Event.Event.ID)
	if row := f.row(t, card.ID); !row.UpdatedAt.Equal(f.clock.now()) {
		t.Fatalf("updated at %s, want %s", row.UpdatedAt, f.clock.now())
	}
}

func TestCardOfAnotherBrand(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	// Ana works at both brands, so only the card decides.
	ana := caller()
	ours := f.program(t, ana, f.brand(t, "Northwind Coffee", ana, nil), nil)
	theirs := f.program(t, ana, f.brand(t, "Southwind Tea", ana, nil), nil)
	card, _ := f.join(t, theirs, "Maria")
	stamped := f.stamp(t, ana, card, 1)

	calls := map[string]func() error{
		"get": func() error { _, err := f.cards.Get(ctx, ana, ours.BrandID, card.Code); return err },
		"stamp": func() error {
			_, err := f.cards.Stamp(ctx, ana, ours.BrandID, card.Code, uuid.New(), 1)
			return err
		},
		"claim": func() error {
			_, err := f.cards.Claim(ctx, ana, ours.BrandID, card.Code, uuid.New(), nil)
			return err
		},
		"delete": func() error { return f.cards.Delete(ctx, ana, ours.BrandID, card.Code) },
	}
	for name, call := range calls {
		if err := call(); !errors.Is(err, ErrCardNotFound) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	_, err := f.cards.Undo(ctx, ana, ours.BrandID, stamped.Event.Event.ID)
	wantErr(t, err, ErrEventNotFound)
	if row := f.row(t, card.ID); row.Stamps != 1 || row.Revision != 2 || row.DeletedAt != nil {
		t.Fatalf("row = %+v", row)
	}
	rows, total, err := f.cards.List(ctx, ana, ours.BrandID, "", "-updated_at", repositories.Page{Page: 1, PerPage: 20})
	if err != nil || total != 0 || len(rows) != 0 {
		t.Fatalf("list = %+v, %d, %v", rows, total, err)
	}
}

func TestCardRoles(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben, cleo, dan := caller(), caller(), caller(), caller()
	root := Caller{ID: uuid.New(), Admin: true}
	brand := f.brand(t, "Northwind Coffee", ana, map[Caller]string{ben: models.RoleEditor, cleo: models.RoleViewer})
	p := f.program(t, ana, brand, nil)

	for _, tt := range []struct {
		name string
		by   Caller
		want error
	}{
		{"owner", ana, nil},
		{"editor", ben, nil},
		{"viewer", cleo, ErrForbidden},
		{"outsider", dan, ErrBrandNotFound},
		{"admin", root, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			card, _ := f.join(t, p, "Maria")
			given := f.stamp(t, ana, card, 8)
			spare := f.stamp(t, ana, card, 1)

			_, _, err := f.cards.List(ctx, tt.by, brand, "", "-updated_at", repositories.Page{Page: 1, PerPage: 20})
			wantErr(t, err, tt.want)
			_, err = f.cards.Get(ctx, tt.by, brand, card.Code)
			wantErr(t, err, tt.want)
			// Undoing does not need to be done by whoever acted.
			_, err = f.cards.Undo(ctx, tt.by, brand, spare.Event.Event.ID)
			wantErr(t, err, tt.want)
			_, err = f.cards.Stamp(ctx, tt.by, brand, card.Code, uuid.New(), 1)
			wantErr(t, err, tt.want)
			_, err = f.cards.Claim(ctx, tt.by, brand, card.Code, uuid.New(), &given.Card.Rewards[0].ID)
			wantErr(t, err, tt.want)
			err = f.cards.Delete(ctx, tt.by, brand, card.Code)
			wantErr(t, err, tt.want)
			if gone := f.row(t, card.ID).DeletedAt != nil; gone != (tt.want == nil) {
				t.Fatalf("deleted = %v", gone)
			}
		})
	}
	// A brand nobody told this service about does not exist, for admins too.
	_, err := f.cards.Get(ctx, root, uuid.New(), "K7P4QX2M")
	wantErr(t, err, ErrBrandNotFound)
}

func TestUnknownCodesAreLimited(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben := caller(), caller()
	brand := f.brand(t, "Northwind Coffee", ana, map[Caller]string{ben: models.RoleEditor})
	p := f.program(t, ana, brand, nil)
	card, _ := f.join(t, p, "Maria")

	// What cannot be a code is not a guess.
	for range maxLookups + 5 {
		_, err := f.cards.Get(ctx, ana, brand, "nonsense!")
		wantErr(t, err, ErrCardNotFound)
	}
	for range maxLookups {
		_, err := f.cards.Get(ctx, ana, brand, newCode())
		wantErr(t, err, ErrCardNotFound)
	}
	_, err := f.cards.Get(ctx, ana, brand, newCode())
	wantErr(t, err, ErrTooManyLookups)
	_, err = f.cards.Stamp(ctx, ana, brand, card.Code, uuid.New(), 1)
	wantErr(t, err, ErrTooManyLookups)
	f.stamp(t, ben, card, 1)
	f.clock.advance(lookupsPeriod)
	f.stamp(t, ana, card, 1)
}

func TestListCards(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	var codes []string
	for i, name := range []string{"Maria", "Ștefan", "ana-maria", "Ioana"} {
		card, _ := f.join(t, p, name)
		codes = append(codes, card.Code)
		f.clock.advance(time.Minute)
		if i > 0 {
			f.stamp(t, ana, card, 3*i)
			f.clock.advance(time.Minute)
		}
	}
	list := func(query, sort string, page repositories.Page) ([]string, int64) {
		t.Helper()
		rows, total, err := f.cards.List(ctx, ana, p.BrandID, query, sort, page)
		if err != nil {
			t.Fatal(err)
		}
		names := make([]string, len(rows))
		for i, r := range rows {
			names[i] = r.Card.FirstName
		}
		return names, total
	}
	all := repositories.Page{Page: 1, PerPage: 20}
	for _, tt := range []struct {
		query, sort string
		page        repositories.Page
		want        string
		total       int64
	}{
		{"", "-updated_at", all, "[Ioana ana-maria Ștefan Maria]", 4},
		{"", "created_at", all, "[Maria Ștefan ana-maria Ioana]", 4},
		{"", "visits", repositories.Page{Page: 1, PerPage: 1}, "[Maria]", 4},
		{"", "created_at", repositories.Page{Page: 2, PerPage: 3}, "[Ioana]", 4},
		{"MARIA", "created_at", all, "[Maria ana-maria]", 2},
		{"tef", "created_at", all, "[Ștefan]", 1},
		{"%", "created_at", all, "[]", 0},
		{"_", "created_at", all, "[]", 0},
		{codes[1], "created_at", all, "[Ștefan]", 1},
		{" " + codes[1][:4] + "-" + codes[1][4:6], "created_at", all, "[Ștefan]", 1},
	} {
		got, total := list(tt.query, tt.sort, tt.page)
		if fmt.Sprint(got) != tt.want || total != tt.total {
			t.Errorf("list %q by %s = %v of %d, want %s of %d", tt.query, tt.sort, got, total, tt.want, tt.total)
		}
	}
	rows, _, err := f.cards.List(ctx, ana, p.BrandID, "Ioana", "-updated_at", all)
	if err != nil || rows[0].UnusedRewards != 1 || rows[0].Card.Stamps != 1 {
		t.Fatalf("Ioana = %+v, %v", rows, err)
	}

	// A deleted card is in no list and its code opens nothing.
	if err := f.cards.Delete(ctx, ana, p.BrandID, codes[3]); err != nil {
		t.Fatal(err)
	}
	if names, total := list("", "created_at", all); total != 3 || len(names) != 3 {
		t.Fatalf("after deleting: %v of %d", names, total)
	}
	_, err = f.cards.Get(ctx, ana, p.BrandID, codes[3])
	wantErr(t, err, ErrCardNotFound)
	wantErr(t, f.cards.Delete(ctx, ana, p.BrandID, codes[3]), ErrCardNotFound)
}

func TestCardHistory(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	card, _ := f.join(t, p, "Maria")
	for range recentEvents {
		f.stamp(t, ana, card, 1)
	}
	given := f.claim(t, ana, card)
	f.undo(t, ana, card, given.Event.Event.ID)
	d, err := f.cards.Get(ctx, ana, p.BrandID, card.Code)
	if err != nil || len(d.Events) != recentEvents {
		t.Fatalf("history = %d events, %v", len(d.Events), err)
	}
	if e := d.Events[0]; e.Event.Type != models.EventClaim || e.Event.UndoneAt == nil || len(e.Rewards) != 0 {
		t.Fatalf("newest = %+v", e)
	}
	// Twenty stamps: the newest left the card at two of three, the third
	// before it earned a reward.
	if len(d.Events[1].Rewards) != 0 || len(d.Events[2].Rewards) != 0 || len(d.Events[3].Rewards) != 1 {
		t.Fatalf("rewards per event: %d, %d, %d", len(d.Events[1].Rewards), len(d.Events[2].Rewards), len(d.Events[3].Rewards))
	}
}
