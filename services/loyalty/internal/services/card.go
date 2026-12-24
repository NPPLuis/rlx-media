package services

import (
	"context"
	"errors"
	"strings"
	"time"
	// The time zone database is built in, so a program's time zone works on
	// a system that does not have one.
	_ "time/tzdata"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

// recentEvents is how many actions a card is shown with.
const recentEvents = 20

// CardState is a card with what its screens show besides the record.
type CardState struct {
	Card models.Card
	// Rewards are the ones earned and not given yet, the oldest first.
	Rewards []models.CardReward
	// RemainingToday is how many stamps the card can still get today, nil
	// when the program has no daily limit.
	RemainingToday *int
}

// EventState is an action on a card with the rewards it earned or gave. An
// undone action has none.
type EventState struct {
	Event   models.CardEvent
	Rewards []models.CardReward
}

// ActionResult is an action and the card as it is now.
type ActionResult struct {
	Event EventState
	Card  CardState
}

// CardDetails is a card with its most recent actions, the newest first.
type CardDetails struct {
	CardState
	Events []EventState
	// Phones are the names of the team's phones that did some of them, by ID.
	// The rest was done by members.
	Phones map[uuid.UUID]string
}

// CardRow is a card in a listing.
type CardRow struct {
	Card          models.Card
	UnusedRewards int
}

// CardService runs the loyalty cards: customers get one, members stamp it
// and give the rewards it earned.
type CardService struct {
	store    *repositories.Store
	tokens   *CardTokens
	wallets  WalletQueue
	newCards *limiter // per connection and program
	lookups  *limiter // unknown codes per member
	now      func() time.Time
}

// NewCardService builds the service.
func NewCardService(store *repositories.Store, tokens *CardTokens, wallets WalletQueue) *CardService {
	return &CardService{
		store:    store,
		tokens:   tokens,
		wallets:  wallets,
		newCards: newLimiter(maxNewCards, newCardsPeriod),
		lookups:  newLimiter(maxLookups, lookupsPeriod),
		now:      utcNow,
	}
}

// List returns one page of a brand's cards. query matches the first name or
// the start of the code. Editors and owners may.
func (s *CardService) List(ctx context.Context, caller Caller, brandID uuid.UUID, query, sort string, page repositories.Page) ([]CardRow, int64, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleEditor, ErrBrandNotFound); err != nil {
		return nil, 0, err
	}
	if _, err := s.store.Programs.FindByBrand(ctx, brandID); err != nil {
		return nil, 0, programErr(err)
	}
	filter := repositories.CardFilter{Name: query, Sort: sort, Page: page}
	if code := cleanCode(query); codeCharacters(code) {
		filter.Code = code
	}
	cards, total, err := s.store.Cards.List(ctx, brandID, filter)
	if err != nil {
		return nil, 0, err
	}
	ids := make([]uuid.UUID, len(cards))
	for i := range cards {
		ids[i] = cards[i].ID
	}
	unused, err := s.store.Rewards.CountUnused(ctx, ids)
	if err != nil {
		return nil, 0, err
	}
	rows := make([]CardRow, len(cards))
	for i := range cards {
		rows[i] = CardRow{Card: cards[i], UnusedRewards: unused[cards[i].ID]}
	}
	return rows, total, nil
}

// Get returns a card with its recent actions. Editors, owners and the phones of
// the team may, but a phone sees no actions.
func (s *CardService) Get(ctx context.Context, caller Caller, brandID uuid.UUID, code string) (*CardDetails, error) {
	if err := mayScan(ctx, s.store, caller, brandID); err != nil {
		return nil, err
	}
	card, err := s.byCode(ctx, caller, brandID, code, s.store.Cards.FindByCode)
	if err != nil {
		return nil, err
	}
	program, err := s.store.Programs.FindByBrand(ctx, brandID)
	if err != nil {
		return nil, programErr(err)
	}
	state, err := cardState(ctx, s.store, program, card, s.now())
	if err != nil {
		return nil, err
	}
	if caller.device() {
		return &CardDetails{CardState: *state}, nil
	}
	recent, err := s.store.Events.Recent(ctx, card.ID, recentEvents)
	if err != nil {
		return nil, err
	}
	events, err := withRewards(ctx, s.store, recent)
	if err != nil {
		return nil, err
	}
	details := &CardDetails{CardState: *state, Events: events}
	details.Phones, err = s.phones(ctx, recent)
	return details, err
}

// Delete deletes a card. Editors and owners may.
func (s *CardService) Delete(ctx context.Context, caller Caller, brandID uuid.UUID, code string) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleEditor, ErrBrandNotFound); err != nil {
			return err
		}
		card, err := s.byCode(ctx, caller, brandID, code, tx.Cards.FindByCodeForUpdate)
		if err != nil {
			return err
		}
		return s.delete(ctx, tx, card.ID)
	})
}

// delete deletes a card and has the wallets told.
func (s *CardService) delete(ctx context.Context, tx *repositories.Store, id uuid.UUID) error {
	now := s.now()
	card, err := tx.Cards.Delete(ctx, id, now)
	if err != nil {
		return cardErr(err)
	}
	return s.wallets.cardsChanged(ctx, tx, []models.Card{*card}, false, now)
}

// phones names the phones of the team among those who did the events.
func (s *CardService) phones(ctx context.Context, events []models.CardEvent) (map[uuid.UUID]string, error) {
	ids := make([]uuid.UUID, len(events))
	for i := range events {
		ids[i] = events[i].ActorID
	}
	return s.store.Team.Names(ctx, ids)
}

// Stamp adds count stamps to a card. Whoever may scan it may. key identifies
// the request: sending it again returns the same action and adds nothing.
func (s *CardService) Stamp(ctx context.Context, caller Caller, brandID uuid.UUID, code string, key uuid.UUID, count int) (*ActionResult, error) {
	var result *ActionResult
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		program, card, err := s.lock(ctx, tx, caller, brandID, code)
		if err != nil {
			return err
		}
		now := s.now()
		event, err := repeated(ctx, tx, card, key, models.EventStamp, count)
		if err != nil {
			return err
		}
		if event == nil {
			if event, err = s.stamp(ctx, tx, program, card, newEvent(card, models.EventStamp, count, caller, key, now)); err != nil {
				return err
			}
		}
		result, err = actionResult(ctx, tx, program, card, event, now)
		return err
	})
	return result, err
}

// Claim gives the customer a reward the card earned: the one named, or the
// oldest when rewardID is nil. Whoever may scan the card may. key works as in
// Stamp.
func (s *CardService) Claim(ctx context.Context, caller Caller, brandID uuid.UUID, code string, key uuid.UUID, rewardID *uuid.UUID) (*ActionResult, error) {
	var result *ActionResult
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		program, card, err := s.lock(ctx, tx, caller, brandID, code)
		if err != nil {
			return err
		}
		now := s.now()
		event, err := repeated(ctx, tx, card, key, models.EventClaim, 1)
		if err != nil {
			return err
		}
		if event == nil {
			if event, err = s.claim(ctx, tx, card, newEvent(card, models.EventClaim, 1, caller, key, now), rewardID); err != nil {
				return err
			}
		}
		if result, err = actionResult(ctx, tx, program, card, event, now); err != nil {
			return err
		}
		// A repeat that names another reward than the one given is not the
		// same request.
		if given := result.Event.Rewards; rewardID != nil && len(given) == 1 && given[0].ID != *rewardID {
			return ErrIdempotencyConflict
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Undo takes back the latest action on a card, up to UndoWindow after it.
// Editors and owners may, whoever did it, and a phone of the team only what it
// did itself. The state of the program does not matter.
func (s *CardService) Undo(ctx context.Context, caller Caller, brandID, eventID uuid.UUID) (*ActionResult, error) {
	var result *ActionResult
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := mayScan(ctx, tx, caller, brandID); err != nil {
			return err
		}
		program, err := tx.Programs.FindByBrandForShare(ctx, brandID)
		if err != nil {
			return eventErr(err)
		}
		card, err := tx.Cards.FindByEventForUpdate(ctx, brandID, eventID)
		if err != nil {
			return eventErr(err)
		}
		// Read after the card is locked, so an undo that ran just before
		// shows.
		event, err := tx.Events.Find(ctx, eventID)
		if err != nil {
			return eventErr(err)
		}
		if caller.device() && event.ActorID != caller.ID {
			return ErrNotYours
		}
		latest := uuid.Nil
		if last, err := tx.Events.Latest(ctx, card.ID); err == nil {
			latest = last.ID
		} else if !errors.Is(err, repositories.ErrNotFound) {
			return err
		}
		now := s.now()
		if err := checkUndo(event, latest, now); err != nil {
			return err
		}

		if event.Type == models.EventStamp {
			err = tx.Rewards.DeleteEarned(ctx, event.ID)
		} else {
			err = tx.Rewards.Unclaim(ctx, event.ID)
		}
		if err != nil {
			return err
		}
		event.UndoneAt = &now
		if err := tx.Events.MarkUndone(ctx, event.ID, now); err != nil {
			return err
		}
		restore(card, event, program)
		if err := s.saveUsed(ctx, tx, card, false, now); err != nil {
			return err
		}
		result, err = actionResult(ctx, tx, program, card, event, now)
		return err
	})
	return result, err
}

// lock opens a card for an action. The program is locked first, only against
// being saved: saving it waits for the actions under way, so an action never
// leaves a card on rules that were just replaced. The card is locked for
// this action alone, so actions on one card run one after the other.
func (s *CardService) lock(ctx context.Context, tx *repositories.Store, caller Caller, brandID uuid.UUID, code string) (*models.Program, *models.Card, error) {
	if err := mayScan(ctx, tx, caller, brandID); err != nil {
		return nil, nil, err
	}
	program, err := tx.Programs.FindByBrandForShare(ctx, brandID)
	if err != nil {
		// A brand without a program has no cards.
		return nil, nil, cardErr(err)
	}
	card, err := s.byCode(ctx, caller, brandID, code, tx.Cards.FindByCodeForUpdate)
	if err != nil {
		return nil, nil, err
	}
	return program, card, nil
}

// byCode finds a card of the brand by the code a member scanned or typed. A
// code that names no card counts towards the member's limit, so cards cannot
// be found by trying codes.
func (s *CardService) byCode(ctx context.Context, caller Caller, brandID uuid.UUID, raw string, find func(context.Context, uuid.UUID, string) (*models.Card, error)) (*models.Card, error) {
	code, ok := parseCode(raw)
	if !ok {
		return nil, ErrCardNotFound
	}
	member, now := caller.ID.String(), s.now()
	if s.lookups.full(member, now) {
		return nil, ErrTooManyLookups
	}
	card, err := find(ctx, brandID, code)
	if errors.Is(err, repositories.ErrNotFound) {
		s.lookups.hit(member, now)
	}
	return card, cardErr(err)
}

// repeated returns the event an idempotency key already made, nil when the
// key is new, and ErrIdempotencyConflict when it made something else.
func repeated(ctx context.Context, tx *repositories.Store, card *models.Card, key uuid.UUID, eventType string, count int) (*models.CardEvent, error) {
	event, err := tx.Events.FindByKey(ctx, card.BrandID, key)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if event.CardID != card.ID || event.Type != eventType || event.Count != count {
		return nil, ErrIdempotencyConflict
	}
	return event, nil
}

// newEvent records an action about to be done, with the card as it is before
// it. Its ID is set when it is stored.
func newEvent(card *models.Card, eventType string, count int, caller Caller, key uuid.UUID, now time.Time) *models.CardEvent {
	return &models.CardEvent{
		CardID:                  card.ID,
		Type:                    eventType,
		Count:                   count,
		ActorID:                 caller.ID,
		IdempotencyKey:          key,
		CreatedAt:               now,
		PrevStamps:              card.Stamps,
		PrevRoundStampsRequired: card.RoundStampsRequired,
		PrevRoundReward:         card.RoundReward,
		PrevVisits:              card.Visits,
	}
}

// stamp adds the event's stamps to the card, with the rewards they earn.
func (s *CardService) stamp(ctx context.Context, tx *repositories.Store, program *models.Program, card *models.Card, event *models.CardEvent) (*models.CardEvent, error) {
	if program.Status != models.StatusActive {
		return nil, ErrProgramNotActive
	}
	remaining, err := remainingToday(ctx, tx, program, card, event.CreatedAt)
	if err != nil {
		return nil, err
	}
	if remaining != nil && event.Count > *remaining {
		return nil, ErrDailyLimit
	}
	if err := storeEvent(ctx, tx, event); err != nil {
		return nil, err
	}
	titles := addStamps(card, program, event.Count)
	rewards := make([]models.CardReward, len(titles))
	for i, title := range titles {
		id, err := uuid.NewV7()
		if err != nil {
			return nil, err
		}
		rewards[i] = models.CardReward{ID: id, CardID: card.ID, Title: title, EarnedEventID: event.ID}
	}
	if err := tx.Rewards.Create(ctx, rewards); err != nil {
		return nil, err
	}
	return event, s.saveUsed(ctx, tx, card, len(rewards) > 0, event.CreatedAt)
}

// claim gives one of the card's unused rewards: the one with rewardID, or
// the oldest when it is nil.
func (s *CardService) claim(ctx context.Context, tx *repositories.Store, card *models.Card, event *models.CardEvent, rewardID *uuid.UUID) (*models.CardEvent, error) {
	unused, err := tx.Rewards.Unused(ctx, card.ID)
	if err != nil {
		return nil, err
	}
	if len(unused) == 0 {
		return nil, ErrNoReward
	}
	reward := unused[0].ID
	if rewardID != nil {
		reward = uuid.Nil
		for _, r := range unused {
			if r.ID == *rewardID {
				reward = r.ID
			}
		}
		if reward == uuid.Nil {
			return nil, ErrRewardNotFound
		}
	}
	if err := storeEvent(ctx, tx, event); err != nil {
		return nil, err
	}
	if err := tx.Rewards.Claim(ctx, reward, event.ID); err != nil {
		return nil, err
	}
	return event, s.saveUsed(ctx, tx, card, false, event.CreatedAt)
}

func storeEvent(ctx context.Context, tx *repositories.Store, event *models.CardEvent) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	event.ID = id
	return tx.Events.Create(ctx, event)
}

// saveUsed stores the card after an action at now and has the wallets told.
// earned is true when the action earned a reward.
func (s *CardService) saveUsed(ctx context.Context, tx *repositories.Store, card *models.Card, earned bool, now time.Time) error {
	card.Revision++
	card.UpdatedAt = now
	if err := tx.Cards.SaveState(ctx, card); err != nil {
		return err
	}
	return s.wallets.cardsChanged(ctx, tx, []models.Card{*card}, earned, now)
}

func actionResult(ctx context.Context, tx *repositories.Store, program *models.Program, card *models.Card, event *models.CardEvent, now time.Time) (*ActionResult, error) {
	events, err := withRewards(ctx, tx, []models.CardEvent{*event})
	if err != nil {
		return nil, err
	}
	state, err := cardState(ctx, tx, program, card, now)
	if err != nil {
		return nil, err
	}
	return &ActionResult{Event: events[0], Card: *state}, nil
}

func cardState(ctx context.Context, store *repositories.Store, program *models.Program, card *models.Card, now time.Time) (*CardState, error) {
	rewards, err := store.Rewards.Unused(ctx, card.ID)
	if err != nil {
		return nil, err
	}
	remaining, err := remainingToday(ctx, store, program, card, now)
	if err != nil {
		return nil, err
	}
	return &CardState{Card: *card, Rewards: rewards, RemainingToday: remaining}, nil
}

// remainingToday is how many stamps the card can still get on now's calendar
// day where the program is, nil without a daily limit.
func remainingToday(ctx context.Context, store *repositories.Store, program *models.Program, card *models.Card, now time.Time) (*int, error) {
	if program.DailyLimit == nil {
		return nil, nil
	}
	loc, err := time.LoadLocation(program.Timezone)
	if err != nil {
		return nil, err
	}
	stamps, err := store.Events.StampsSince(ctx, card.ID, now.Add(-longestDay))
	if err != nil {
		return nil, err
	}
	// The limit may have been lowered after today's stamps.
	remaining := max(0, *program.DailyLimit-stampsToday(stamps, now, loc))
	return &remaining, nil
}

// withRewards adds to each event the rewards it earned or gave.
func withRewards(ctx context.Context, store *repositories.Store, events []models.CardEvent) ([]EventState, error) {
	ids := make([]uuid.UUID, len(events))
	for i := range events {
		ids[i] = events[i].ID
	}
	rewards, err := store.Rewards.ForEvents(ctx, ids)
	if err != nil {
		return nil, err
	}
	states := make([]EventState, len(events))
	for i, event := range events {
		states[i].Event = event
		for _, r := range rewards {
			earned := r.EarnedEventID == event.ID
			given := r.ClaimedEventID != nil && *r.ClaimedEventID == event.ID
			if earned || given {
				states[i].Rewards = append(states[i].Rewards, r)
			}
		}
	}
	return states, nil
}

// cleanName trims a first name and joins its parts with single spaces.
func cleanName(name string) string { return strings.Join(strings.Fields(name), " ") }

func cardErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrCardNotFound
	}
	return err
}

func eventErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrEventNotFound
	}
	return err
}
