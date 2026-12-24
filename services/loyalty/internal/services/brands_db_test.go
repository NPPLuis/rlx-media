package services

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

func (f *fixture) role(t *testing.T, brand uuid.UUID, c Caller) string {
	t.Helper()
	role, err := f.store.Members.Role(context.Background(), brand, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	return role
}

func (f *fixture) brandName(t *testing.T, brand uuid.UUID) string {
	t.Helper()
	b, err := f.store.Brands.Find(context.Background(), brand)
	if err != nil {
		t.Fatal(err)
	}
	return b.Name
}

func TestBrandEvents(t *testing.T) {
	f := newFixture(t)
	ana, ben := caller(), caller()
	brand := f.brand(t, "Northwind Coffee", ana, nil)
	member := func(eventType, role string) events.Incoming {
		return brandEvent(t, eventType, events.CollaboratorData{BrandID: brand, UserID: ben.ID, Role: role})
	}
	named := func(name string, at time.Time) events.Incoming {
		return brandEvent(t, events.TypeBrandUpdated, events.BrandData{BrandID: brand, Name: name, OwnerID: ana.ID, UpdatedAt: at})
	}
	if f.role(t, brand, ana) != models.RoleOwner || f.role(t, brand, ben) != "" || f.brandName(t, brand) != "Northwind Coffee" {
		t.Fatal("brand.created was not applied")
	}

	f.apply(t, member(events.TypeCollaboratorAdded, models.RoleViewer))
	if r := f.role(t, brand, ben); r != models.RoleViewer {
		t.Fatalf("role = %q after being added", r)
	}
	f.apply(t, member(events.TypeCollaboratorUpdated, models.RoleEditor))
	if r := f.role(t, brand, ben); r != models.RoleEditor {
		t.Fatalf("role = %q after a change", r)
	}
	f.apply(t, member(events.TypeCollaboratorRemoved, models.RoleEditor))
	if r := f.role(t, brand, ben); r != "" {
		t.Fatalf("role = %q after being removed", r)
	}

	at := f.clock.now()
	f.apply(t, named("Westwind", at.Add(time.Minute)), named("Eastwind", at.Add(time.Second)))
	if name := f.brandName(t, brand); name != "Westwind" {
		t.Fatalf("name = %q: an older change replaced a newer one", name)
	}

	// A brand first heard of through a change is known from then on.
	late := uuid.Must(uuid.NewV7())
	f.apply(t, brandEvent(t, events.TypeBrandUpdated, map[string]any{"brand_id": late, "name": "Southwind Tea", "owner_id": ben.ID}))
	if f.role(t, late, ben) != models.RoleOwner || f.brandName(t, late) != "Southwind Tea" {
		t.Fatal("brand.updated did not make the brand known")
	}

	// Events about files and folders are none of this service's business.
	f.apply(t, brandEvent(t, "brand.resource_added", map[string]any{"brand_id": brand}))
}

func TestEventDeliveredTwice(t *testing.T) {
	f := newFixture(t)
	ana, ben := caller(), caller()
	brand := f.brand(t, "Northwind Coffee", ana, nil)
	added := brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: brand, UserID: ben.ID, Role: models.RoleEditor})
	removed := brandEvent(t, events.TypeCollaboratorRemoved, events.CollaboratorData{BrandID: brand, UserID: ben.ID, Role: models.RoleEditor})

	// Were the second delivery applied, Ben would be back on the brand.
	f.apply(t, added, removed, added)
	if r := f.role(t, brand, ben); r != "" {
		t.Fatalf("role = %q: an event was applied twice", r)
	}
	if n := f.count(t, &models.ProcessedEvent{}, "id = ?", added.ID); n != 1 {
		t.Fatalf("the event is recorded %d times", n)
	}

	// The same for a deleted brand: a repeat must not delete again.
	p := f.program(t, ana, brand, nil)
	card, _ := f.join(t, p, "Maria")
	deleted := brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: brand})
	f.apply(t, deleted)
	first := f.row(t, card.ID)
	f.clock.advance(time.Hour)
	f.apply(t, deleted)
	if again := f.row(t, card.ID); !again.DeletedAt.Equal(*first.DeletedAt) || again.Revision != first.Revision {
		t.Fatalf("row = %+v, then %+v", first, again)
	}
}

func TestMalformedEvents(t *testing.T) {
	f := newFixture(t)
	brand, user := uuid.New(), uuid.New()
	for name, event := range map[string]events.Incoming{
		"no brand":        brandEvent(t, events.TypeBrandCreated, map[string]any{"owner_id": user}),
		"no owner":        brandEvent(t, events.TypeBrandUpdated, map[string]any{"brand_id": brand, "name": "Northwind"}),
		"not an object":   brandEvent(t, events.TypeBrandCreated, "brand"),
		"no user":         brandEvent(t, events.TypeCollaboratorAdded, map[string]any{"brand_id": brand, "role": "editor"}),
		"unknown role":    brandEvent(t, events.TypeCollaboratorUpdated, map[string]any{"brand_id": brand, "user_id": user, "role": "barista"}),
		"removed nobody":  brandEvent(t, events.TypeCollaboratorRemoved, map[string]any{"brand_id": brand}),
		"deleted nothing": brandEvent(t, events.TypeBrandDeleted, map[string]any{}),
		"broken data":     {ID: uuid.New(), Type: events.TypeBrandDeleted, Data: json.RawMessage(`{`)},
	} {
		t.Run(name, func(t *testing.T) {
			wantErr(t, f.sync.HandleBrandEvent(context.Background(), event), events.ErrMalformed)
		})
	}
	if n := f.count(t, &models.BrandMember{}, "true"); n != 0 {
		t.Fatalf("%d memberships were stored", n)
	}
}

func TestBrandDeleted(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	card, token := f.join(t, p, "Maria")
	f.stamp(t, ana, card, 9)
	other, q := f.shop(t, nil)
	kept, keptToken := f.join(t, q, "Ioana")
	f.stamp(t, other, kept, 1)

	f.apply(t, brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: p.BrandID}))
	row := f.row(t, card.ID)
	if row.FirstName != "" || row.DeletedAt == nil {
		t.Fatalf("card = %+v", row)
	}
	if f.role(t, p.BrandID, ana) != "" || f.count(t, &models.Brand{}, "id = ?", p.BrandID) != 0 {
		t.Fatal("the copy of the brand is still there")
	}
	_, err := f.programs.Get(ctx, ana, p.BrandID)
	wantErr(t, err, ErrBrandNotFound)
	_, err = f.programs.Get(ctx, Caller{ID: uuid.New(), Admin: true}, p.BrandID)
	wantErr(t, err, ErrBrandNotFound)
	_, err = f.cards.PublicProgram(ctx, p.Slug)
	wantErr(t, err, ErrProgramNotFound)
	_, err = f.cards.CustomerCard(ctx, token)
	wantErr(t, err, ErrCardNotFound)

	// The rows stay for thirty days, for the wallets, and then go.
	f.clock.advance(deletedDays * 24 * time.Hour)
	if err := f.retention.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if f.count(t, &models.Program{}, "id = ?", p.ID) != 1 || f.count(t, &models.Card{}, "id = ?", card.ID) != 1 {
		t.Fatal("the rows went before the thirty days were over")
	}
	f.clock.advance(time.Second)
	if err := f.retention.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	for name, n := range map[string]int64{
		"programs": f.count(t, &models.Program{}, "id = ?", p.ID),
		"cards":    f.count(t, &models.Card{}, "id = ?", card.ID),
		"events":   f.count(t, &models.CardEvent{}, "card_id = ?", card.ID),
		"rewards":  f.count(t, &models.CardReward{}, "card_id = ?", card.ID),
	} {
		if n != 0 {
			t.Errorf("%d %s are left", n, name)
		}
	}
	if _, err := f.cards.CustomerCard(ctx, keptToken); err != nil {
		t.Fatalf("the other brand's card: %v", err)
	}
}

// A program made while its brand is being deleted must not outlive the brand:
// nobody would be left to close it.
func TestProgramMadeDuringTheDeletion(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	owner := caller()

	// The deletion came first and the program waits for it.
	brandID := f.brand(t, "Northwind Coffee", owner, nil)
	done := make(chan error, 1)
	err := f.store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := f.sync.closeBrand(ctx, tx, brandID, f.clock.now()); err != nil {
			return err
		}
		go func() {
			_, _, err := f.programs.Save(ctx, owner, brandID, coffee())
			done <- err
		}()
		return waitForLocks(f, 1, done)
	})
	if err != nil {
		t.Fatal(err)
	}
	wantErr(t, <-done, ErrBrandNotFound)
	if n := f.count(t, &models.Program{}, "brand_id = ?", brandID); n != 0 {
		t.Fatalf("%d programs of a deleted brand", n)
	}

	// The program came first and the deletion waits for it.
	brandID = f.brand(t, "Northwind Tea", owner, nil)
	deletion := brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: brandID})
	err = f.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := createProgram(ctx, tx, owner, brandID, coffee(), f.clock.now()); err != nil {
			return err
		}
		go func() { done <- f.sync.HandleBrandEvent(ctx, deletion) }()
		return waitForLocks(f, 1, done)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, &models.Program{}, "brand_id = ? AND closed_at IS NOT NULL", brandID); n != 1 {
		t.Fatal("the program of a deleted brand is still open")
	}
}

func TestRetention(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	const day = 24 * time.Hour
	start := f.clock.now()
	unstamped, _ := f.join(t, p, "Maria")
	undone, _ := f.join(t, p, "Ioana")
	used, _ := f.join(t, p, "Radu")
	f.undo(t, ana, undone, f.stamp(t, ana, undone, 1).Event.Event.ID)
	f.stamp(t, ana, used, 1)
	// Saving the program changes empty cards, which is not using them.
	f.clock.advance(10 * day)
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.StampsRequired = 5 })

	sweep := func(at time.Time) {
		t.Helper()
		f.clock.set(at)
		if err := f.retention.Sweep(ctx); err != nil {
			t.Fatal(err)
		}
	}
	deleted := func(card *models.Card) bool { return f.row(t, card.ID).DeletedAt != nil }

	sweep(start.Add(30 * day))
	if deleted(unstamped) || deleted(undone) || deleted(used) {
		t.Fatal("a card went within thirty days")
	}
	sweep(start.Add(30*day + time.Second))
	if !deleted(unstamped) || !deleted(undone) || deleted(used) {
		t.Fatal("after thirty days only the cards without a stamp should go")
	}
	if name := f.row(t, unstamped.ID).FirstName; name != "" {
		t.Fatalf("first name = %q", name)
	}
	sweep(start.Add(60*day + 2*time.Second))
	if f.count(t, &models.Card{}, "id = ?", unstamped.ID) != 0 {
		t.Fatal("the row of a deleted card stayed longer than thirty days")
	}

	twoYears := start.AddDate(unusedYears, 0, 0)
	sweep(twoYears)
	if deleted(used) {
		t.Fatal("a card went within two years of its last use")
	}
	sweep(twoYears.Add(time.Second))
	if !deleted(used) {
		t.Fatal("a card stayed two years after its last use")
	}
}

func TestRetentionKeepsWhatIsUsed(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	card, _ := f.join(t, p, "Maria")
	for range 5 {
		f.stamp(t, ana, card, 1)
		f.clock.advance(300 * 24 * time.Hour)
		if err := f.retention.Sweep(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if f.row(t, card.ID).DeletedAt != nil {
		t.Fatal("a card used every year was deleted")
	}
}
