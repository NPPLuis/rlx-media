package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

// These tests run against a real PostgreSQL database and are skipped unless
// TEST_DATABASE_URL is set (see databasetest).

func newProgram(slug string) *models.Program {
	return &models.Program{
		ID: uuid.Must(uuid.NewV7()), BrandID: uuid.New(), Slug: slug, Status: models.StatusActive, Name: "Coffee card",
		Reward: "Free coffee", StampsRequired: 8, Timezone: "Europe/Bucharest", Locale: "ro", DesignVersion: 1, Version: 1,
		CreatedBy: uuid.New(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
}

func newCard(p *models.Program, code string) *models.Card {
	return &models.Card{
		ID: uuid.Must(uuid.NewV7()), ProgramID: p.ID, BrandID: p.BrandID, Code: code, FirstName: "Maria",
		RoundStampsRequired: 8, RoundReward: "Free coffee", Revision: 1, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
	}
}

// A taken code or address must leave the transaction usable, because the
// caller tries another one in it.
func TestTakenInATransaction(t *testing.T) {
	store := NewStore(databasetest.Open(t))
	ctx := context.Background()
	err := store.Transaction(ctx, func(tx *Store) error {
		p := newProgram("northwind-coffee")
		if err := tx.Programs.Create(ctx, p); err != nil {
			return err
		}
		if err := tx.Programs.Create(ctx, newProgram("northwind-coffee")); !errors.Is(err, ErrDuplicate) {
			t.Errorf("a taken address: %v", err)
		}
		again := newProgram("another-address")
		again.BrandID = p.BrandID
		if err := tx.Programs.Create(ctx, again); !errors.Is(err, ErrDuplicate) {
			t.Errorf("a second program of a brand: %v", err)
		}
		if err := tx.Cards.Create(ctx, newCard(p, "K7P4QX2M")); err != nil {
			return err
		}
		if err := tx.Cards.Create(ctx, newCard(p, "K7P4QX2M")); !errors.Is(err, ErrDuplicate) {
			t.Errorf("a taken code: %v", err)
		}
		return tx.Cards.Create(ctx, newCard(p, "K7P4QX2N"))
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The database itself refuses rows that break the rules, whatever the code
// above it does.
func TestConstraints(t *testing.T) {
	db := databasetest.Open(t)
	ctx := context.Background()
	store := NewStore(db)
	p := newProgram("northwind-coffee")
	if err := store.Programs.Create(ctx, p); err != nil {
		t.Fatal(err)
	}
	card := newCard(p, "K7P4QX2M")
	if err := store.Cards.Create(ctx, card); err != nil {
		t.Fatal(err)
	}
	event := &models.CardEvent{
		ID: uuid.Must(uuid.NewV7()), CardID: card.ID, Type: models.EventStamp, Count: 1, ActorID: uuid.New(), IdempotencyKey: uuid.New(),
		CreatedAt: time.Now().UTC(), PrevRoundStampsRequired: 8, PrevRoundReward: "Free coffee",
	}
	if err := store.Events.Create(ctx, event); err != nil {
		t.Fatal(err)
	}

	for _, set := range []string{
		"programs SET status = 'open'",
		"programs SET stamps_required = 2",
		"programs SET stamps_required = 13",
		"programs SET daily_limit = 0",
		"programs SET daily_limit = 11",
		"programs SET locale = 'fr'",
		"programs SET name = ''",
		"programs SET reward = repeat('a', 81)",
		"programs SET slug = 'Not a slug'",
		"programs SET style = '[]'",
		"cards SET code = 'K7P4QX2O'",
		"cards SET code = 'k7p4qx2m'",
		"cards SET stamps = 8",
		"cards SET stamps = -1",
		"cards SET visits = -1",
		"cards SET first_name = ''",
		"cards SET deleted_at = now()",
		"card_events SET type = 'gift'",
		"card_events SET count = 11",
		"card_events SET type = 'claim', count = 2",
	} {
		if err := db.Exec("UPDATE " + set).Error; !errors.Is(err, gorm.ErrCheckConstraintViolated) {
			t.Errorf("UPDATE %s: %v", set, err)
		}
	}
	for _, set := range []string{
		"programs SET daily_limit = NULL",
		"cards SET stamps = 7",
		"cards SET deleted_at = now(), first_name = ''",
	} {
		if err := db.Exec("UPDATE " + set).Error; err != nil {
			t.Errorf("UPDATE %s: %v", set, err)
		}
	}

	repeat := *event
	repeat.ID = uuid.Must(uuid.NewV7())
	if err := store.Events.Create(ctx, &repeat); !errors.Is(err, ErrDuplicate) {
		t.Errorf("the same key twice on a card: %v", err)
	}
}
