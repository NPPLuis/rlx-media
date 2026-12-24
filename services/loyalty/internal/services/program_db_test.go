package services

import (
	"context"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

func TestSaveProgram(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	brand := f.brand(t, "Cafeneaua Boabă", ana, nil)

	_, err := f.programs.Get(ctx, ana, brand)
	wantErr(t, err, ErrProgramNotFound)
	_, err = f.programs.Stats(ctx, ana, brand)
	wantErr(t, err, ErrProgramNotFound)

	in := coffee()
	in.Name, in.Reward = "  Coffee card ", " Free coffee "
	in.Status = models.StatusDraft
	in.DisplayName = &[]string{" Boabă "}[0]
	in.DailyLimit = intPtr(1)
	in.Style.Background = "#1F6F4A"
	created, isNew, err := f.programs.Save(ctx, ana, brand, in)
	if err != nil || !isNew {
		t.Fatalf("create = %v, %v", isNew, err)
	}
	if created.Slug != "cafeneaua-boaba" || created.Version != 1 || created.DesignVersion != 1 || created.CreatedBy != ana.ID ||
		created.Name != "Coffee card" || created.Reward != "Free coffee" || *created.DisplayName != "Boabă" || created.Style.Background != "#1f6f4a" {
		t.Fatalf("created = %+v", created)
	}
	stored, err := f.programs.Get(ctx, ana, brand)
	if err != nil {
		t.Fatal(err)
	}
	created.CreatedAt, created.UpdatedAt = stored.CreatedAt, stored.UpdatedAt
	if !reflect.DeepEqual(stored, created) {
		t.Fatalf("stored  %+v\ncreated %+v", stored, created)
	}
	if !stored.CreatedAt.Equal(f.clock.now()) {
		t.Fatalf("created at %s", stored.CreatedAt)
	}

	f.clock.advance(time.Hour)
	save := func(version int, edit func(*ProgramInput)) *models.Program {
		t.Helper()
		next := in
		next.Version = version
		if edit != nil {
			edit(&next)
		}
		p, isNew, err := f.programs.Save(ctx, ana, brand, next)
		if err != nil || isNew {
			t.Fatalf("save = %v, %v", isNew, err)
		}
		return p
	}
	versions := func(p *models.Program, version, design int) {
		t.Helper()
		if p.Version != version || p.DesignVersion != design {
			t.Fatalf("version %d, design %d, want %d and %d", p.Version, p.DesignVersion, version, design)
		}
	}
	// Saving the same again is no change, whatever the spelling.
	p := save(1, nil)
	versions(p, 1, 1)
	if !p.UpdatedAt.Equal(stored.UpdatedAt) {
		t.Fatal("an unchanged save moved updated_at")
	}
	// What does not show on the card leaves the design version alone.
	versions(save(1, func(in *ProgramInput) { in.Status = models.StatusActive }), 2, 1)
	in.Status = models.StatusActive
	versions(save(2, func(in *ProgramInput) { in.Timezone = "Europe/London" }), 3, 1)
	p = save(3, func(in *ProgramInput) { in.Style.Shape = "square" })
	versions(p, 4, 2)
	if !p.UpdatedAt.Equal(f.clock.now()) {
		t.Fatalf("updated at %s", p.UpdatedAt)
	}
	versions(save(4, func(in *ProgramInput) { in.Texts.Links = nil }), 5, 3)
	p = save(5, func(in *ProgramInput) { in.DisplayName, in.DailyLimit, in.Texts.Links = nil, nil, nil })
	versions(p, 6, 4)
	stored, err = f.programs.Get(ctx, ana, brand)
	if err != nil || stored.DisplayName != nil || stored.DailyLimit != nil || stored.Texts.Links == nil || len(stored.Texts.Links) != 0 {
		t.Fatalf("stored = %+v, %v", stored, err)
	}

	for name, version := range map[string]int{"older": 5, "newer": 7, "none": 0} {
		next := in
		next.Version = version
		if _, _, err := f.programs.Save(ctx, ana, brand, next); err != ErrVersionConflict {
			t.Errorf("%s version: err = %v", name, err)
		}
	}
	next := in
	next.Version, next.Status = 6, models.StatusDraft
	_, _, err = f.programs.Save(ctx, ana, brand, next)
	wantErr(t, err, ErrBackToDraft)
	next.Status = models.StatusPaused
	if p, _, err := f.programs.Save(ctx, ana, brand, next); err != nil || p.Status != models.StatusPaused {
		t.Fatalf("pause = %+v, %v", p, err)
	}

	other := f.brand(t, "Southwind Tea", ana, nil)
	next.Version = 3
	_, _, err = f.programs.Save(ctx, ana, other, next)
	wantErr(t, err, ErrProgramNotFound)
}

func TestProgramSlugs(t *testing.T) {
	f := newFixture(t)
	ana := caller()
	first := f.program(t, ana, f.brand(t, "Northwind Coffee", ana, nil), nil)
	second := f.program(t, ana, f.brand(t, "Northwind  coffee!", ana, nil), nil)
	if first.Slug != "northwind-coffee" || !strings.HasPrefix(second.Slug, "northwind-coffee-") {
		t.Fatalf("slugs = %q, %q", first.Slug, second.Slug)
	}
	// The address is on printed posters: a new name must not change it.
	f.clock.advance(time.Minute)
	f.apply(t, brandEvent(t, events.TypeBrandUpdated, events.BrandData{BrandID: first.BrandID, Name: "Westwind", OwnerID: ana.ID, UpdatedAt: f.clock.now()}))
	if p := f.change(t, ana, first.BrandID, func(in *ProgramInput) { in.Name = "Tea card" }); p.Slug != first.Slug {
		t.Fatalf("slug changed to %q", p.Slug)
	}
}

func TestCreateProgramAtTheSameTime(t *testing.T) {
	f := newFixture(t)
	ana := caller()
	brand := f.brand(t, "Northwind Coffee", ana, nil)
	const people = 5
	errs := make([]error, people)
	var wg sync.WaitGroup
	for i := range people {
		wg.Go(func() { _, _, errs[i] = f.programs.Save(context.Background(), ana, brand, coffee()) })
	}
	wg.Wait()
	created := 0
	for _, err := range errs {
		if err == nil {
			created++
		} else {
			wantErr(t, err, ErrVersionConflict)
		}
	}
	if created != 1 {
		t.Fatalf("%d programs were created", created)
	}
}

func TestProgramRoles(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben, cleo, dan := caller(), caller(), caller(), caller()
	root := Caller{ID: uuid.New(), Admin: true}
	members := map[Caller]string{ben: models.RoleEditor, cleo: models.RoleViewer}

	for _, tt := range []struct {
		name       string
		by         Caller
		read, save error
	}{
		{"owner", ana, nil, nil},
		{"editor", ben, nil, nil},
		{"viewer", cleo, nil, ErrForbidden},
		{"outsider", dan, ErrBrandNotFound, ErrBrandNotFound},
		{"admin", root, nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			brand := f.brand(t, "Northwind Coffee", ana, members)
			_, _, err := f.programs.Save(ctx, tt.by, brand, coffee())
			wantErr(t, err, tt.save)
			if tt.save != nil {
				f.program(t, ana, brand, nil)
			}
			_, err = f.programs.Get(ctx, tt.by, brand)
			wantErr(t, err, tt.read)
			_, err = f.programs.Stats(ctx, tt.by, brand)
			wantErr(t, err, tt.read)
			next := coffee()
			next.Version, next.Name = 1, "Tea card"
			_, _, err = f.programs.Save(ctx, tt.by, brand, next)
			wantErr(t, err, tt.save)
		})
	}
	_, _, err := f.programs.Save(ctx, root, uuid.New(), coffee())
	wantErr(t, err, ErrBrandNotFound)
}

func TestStats(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	if s, err := f.programs.Stats(ctx, ana, p.BrandID); err != nil || *s != (models.ProgramStats{}) {
		t.Fatalf("stats of a new program = %+v, %v", s, err)
	}
	maria, _ := f.join(t, p, "Maria")
	ioana, _ := f.join(t, p, "Ioana")
	f.join(t, p, "Radu")
	gone, _ := f.join(t, p, "Dan")
	f.stamp(t, ana, maria, 7)
	f.claim(t, ana, maria)
	f.stamp(t, ana, ioana, 3)
	undone := f.stamp(t, ana, ioana, 2)
	f.undo(t, ana, ioana, undone.Event.Event.ID)
	f.stamp(t, ana, gone, 4)
	if err := f.cards.Delete(ctx, ana, p.BrandID, gone.Code); err != nil {
		t.Fatal(err)
	}
	// Another brand's cards are not counted.
	ben, q := f.shop(t, nil)
	other, _ := f.join(t, q, "Vlad")
	f.stamp(t, ben, other, 5)

	want := models.ProgramStats{Cards: 3, CardsInRound: 1, Stamps: 10, RewardsEarned: 3, RewardsClaimed: 1}
	if s, err := f.programs.Stats(ctx, ana, p.BrandID); err != nil || *s != want {
		t.Fatalf("stats = %+v, %v, want %+v", s, err, want)
	}
}

func TestDeleteProgram(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	editor := caller()
	ana, first, maria := f.saved(t, nil)
	f.apply(t, brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: first.BrandID, UserID: editor.ID, Role: models.RoleEditor}))
	other, otherProgram := f.shop(t, nil)
	stranger, _ := f.join(t, otherProgram, "Radu")

	wantErr(t, f.programs.Delete(ctx, editor, first.BrandID, first.Version), ErrForbidden)
	wantErr(t, f.programs.Delete(ctx, other, first.BrandID, first.Version), ErrBrandNotFound)
	wantErr(t, f.programs.Delete(ctx, ana, first.BrandID, first.Version+1), ErrVersionConflict)
	if f.row(t, maria.ID).DeletedAt != nil {
		t.Fatal("a refused deletion took a card")
	}
	if err := f.programs.Delete(ctx, ana, first.BrandID, first.Version); err != nil {
		t.Fatal(err)
	}
	_, err := f.programs.Get(ctx, ana, first.BrandID)
	wantErr(t, err, ErrProgramNotFound)
	wantErr(t, f.programs.Delete(ctx, ana, first.BrandID, first.Version), ErrProgramNotFound)
	if row := f.row(t, maria.ID); row.DeletedAt == nil || row.FirstName != "" {
		t.Fatalf("the card is still %+v", row)
	}
	if f.row(t, stranger.ID).DeletedAt != nil {
		t.Fatal("another brand's card went too")
	}
	want(t, f.work(t), "delete")

	// The next program starts over, under an address of its own.
	second := f.program(t, ana, first.BrandID, nil)
	if second.ID == first.ID || second.Slug == first.Slug || second.Version != 1 {
		t.Fatalf("second = %+v", second)
	}
	if stats, err := f.programs.Stats(ctx, ana, first.BrandID); err != nil || stats.Cards != 0 {
		t.Fatalf("stats = %+v, %v", stats, err)
	}
	ioana, _ := f.join(t, second, "Ioana")
	f.stamp(t, ana, ioana, 1)

	// It can be deleted as well, and both are removed for good later.
	if err := f.programs.Delete(ctx, ana, first.BrandID, second.Version); err != nil {
		t.Fatal(err)
	}
	third := f.program(t, ana, first.BrandID, nil)
	f.clock.advance(31 * 24 * time.Hour)
	if err := f.retention.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, &models.Program{}, "brand_id = ?", first.BrandID); n != 1 {
		t.Fatalf("%d programs are left", n)
	}
	if p, err := f.programs.Get(ctx, ana, first.BrandID); err != nil || p.ID != third.ID {
		t.Fatalf("left = %+v, %v", p, err)
	}
}
