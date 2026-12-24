package services

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/google"
)

var (
	busy    = &google.Error{Status: 503, Message: "try later"}
	refused = &google.Error{Status: 400, Message: "Image cannot be loaded."}
)

func (f *fixture) worker() *WalletWorker {
	w := f.wallets.Workers()[0]
	w.now = f.clock.now
	return w
}

// work carries out everything that is due and returns what Google was sent.
func (f *fixture) work(t *testing.T) []string {
	t.Helper()
	w := f.worker()
	for n := 0; w.RunNext(context.Background()); n++ {
		if n > 1000 {
			t.Fatal("the worker never gets done")
		}
	}
	return f.google.took()
}

func (f *fixture) jobs(t *testing.T) int64 { return f.count(t, &models.WalletJob{}, "true") }

// workApple is work for Apple Wallet. It returns the push tokens that were
// used.
func (f *fixture) workApple(t *testing.T) []string {
	t.Helper()
	w := f.wallets.Workers()[1]
	w.now = f.clock.now
	for n := 0; w.RunNext(context.Background()); n++ {
		if n > 1000 {
			t.Fatal("the worker never gets done")
		}
	}
	return f.apple.took()
}

// saved is a shop whose customer Maria has her card in Google Wallet, with
// nothing left to tell.
func (f *fixture) saved(t *testing.T, edit func(*ProgramInput)) (Caller, *models.Program, *models.Card) {
	t.Helper()
	ana, p := f.shop(t, edit)
	maria, token := f.join(t, p, "Maria")
	if _, err := f.wallets.SaveToGoogle(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(settleTime)
	f.work(t)
	if n := f.jobs(t); n != 0 {
		t.Fatalf("%d jobs are left", n)
	}
	return ana, p, maria
}

func want(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("Google was sent %q, want %q", got, want)
	}
}

func TestSaveToGoogle(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.Texts.Terms, in.Texts.Contact = "One a day", "Main street 1" })
	maria, token := f.join(t, p, "Maria")
	f.stamp(t, ana, maria, 3)
	if n := f.count(t, &models.WalletJob{}, "kind = 'google_object'"); n != 0 {
		t.Fatal("Google would hear of a card nobody added")
	}

	url, err := f.wallets.SaveToGoogle(ctx, token)
	if err != nil || url != "https://pay.example/"+p.ID.String()+"/"+maria.ID.String() {
		t.Fatalf("url = %q, %v", url, err)
	}
	want(t, f.google.took(), "program", "card")
	class := f.google.programs[p.ID.String()]
	if class.Brand != "Northwind Coffee" || class.Name != "Coffee card" || class.Language != "ro" || class.Background != "#1f6f4a" ||
		class.LogoURL != "https://cards.example.com/join/northwind-coffee/images/1/logo.png" || class.CustomerLabel != "Nume" ||
		!slices.Equal(class.Texts, []google.Text{{ID: "terms", Title: "Condiții", Body: "One a day"}, {ID: "contact", Title: "Contact", Body: "Main street 1"}}) ||
		!slices.Equal(class.Links, []google.Link{{Label: "Site", URL: "https://northwind.example"}}) {
		t.Fatalf("program = %+v", class)
	}
	card := f.google.cards[maria.ID.String()]
	if card.ProgramID != p.ID.String() || card.Scan != "RLX:"+maria.Code || card.Code != maria.Code[:4]+" "+maria.Code[4:] || card.Customer != "Maria" ||
		card.Stamps != (google.Count{Label: "Ștampile", Value: "3/8"}) || card.Rewards != (google.Count{Label: "Premii", Value: "0"}) ||
		card.PictureURL != "https://cards.example.com/join/northwind-coffee/images/1/hero-3-of-8.png" || card.PictureText != "3 din 8 ștampile" {
		t.Fatalf("card = %+v", card)
	}
	if strings.Contains(card.Scan, token) {
		t.Fatal("the QR code opens the customer's card")
	}
	// The program is already there the second time.
	if _, err := f.wallets.SaveToGoogle(ctx, token); err != nil {
		t.Fatal(err)
	}
	want(t, f.google.took(), "card")

	_, err = f.wallets.SaveToGoogle(ctx, "nonsense")
	wantErr(t, err, ErrCardNotFound)
	if err := f.cards.DeleteCustomerCard(ctx, token); err != nil {
		t.Fatal(err)
	}
	_, err = f.wallets.SaveToGoogle(ctx, token)
	wantErr(t, err, ErrCardNotFound)
	_, err = NewWalletService(f.store, f.cards.tokens, NewAddresses(""), f.pictures, Wallets{}).SaveToGoogle(ctx, token)
	wantErr(t, err, ErrWalletNotConfigured)
}

func TestOneCardCannotUseUpGoogle(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	_, p := f.shop(t, nil)
	_, token := f.join(t, p, "Maria")
	_, other := f.join(t, p, "Ioana")
	for range maxGoogleSaves {
		if _, err := f.wallets.SaveToGoogle(ctx, token); err != nil {
			t.Fatal(err)
		}
	}
	f.google.took()
	_, err := f.wallets.SaveToGoogle(ctx, token)
	wantErr(t, err, ErrTooManySaves)
	want(t, f.google.took())
	if _, err := f.wallets.SaveToGoogle(ctx, other); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(googleSavesPeriod)
	if _, err := f.wallets.SaveToGoogle(ctx, token); err != nil {
		t.Fatal(err)
	}
}

func TestGoogleHearsOfEveryAction(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p, maria := f.saved(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	shows := func(stamps, rewards string, picture string) {
		t.Helper()
		c := f.google.cards[maria.ID.String()]
		if c.Stamps.Value != stamps || c.Rewards.Value != rewards || !strings.HasSuffix(c.PictureURL, "/1/"+picture) {
			t.Fatalf("Google shows %s stamps, %s rewards and %s, want %s, %s and %s", c.Stamps.Value, c.Rewards.Value, c.PictureURL, stamps, rewards, picture)
		}
	}
	f.stamp(t, ana, maria, 2)
	want(t, f.work(t), "card")
	shows("2/3", "0", "hero-2-of-3.png")
	// Only an earned reward makes the phone ring. The full card stays until the
	// next stamp.
	f.stamp(t, ana, maria, 1)
	want(t, f.work(t), "card!")
	shows("3/3", "1", "hero-3-of-3.png")
	given := f.claim(t, ana, maria)
	want(t, f.work(t), "card")
	shows("0/3", "0", "hero-0-of-3.png")
	f.undo(t, ana, maria, given.Event.Event.ID)
	want(t, f.work(t), "card")
	shows("3/3", "1", "hero-3-of-3.png")
	// Several changes before the worker comes are sent once, as things are.
	f.stamp(t, ana, maria, 1)
	f.stamp(t, ana, maria, 1)
	earned := f.stamp(t, ana, maria, 1)
	f.undo(t, ana, maria, earned.Event.Event.ID)
	want(t, f.work(t), "card")
	shows("2/3", "1", "hero-2-of-3.png")

	// A card that is not in Google Wallet is none of its business.
	ioana, _ := f.join(t, p, "Ioana")
	f.stamp(t, ana, ioana, 1)
	want(t, f.work(t))
	if err := f.cards.Delete(ctx, ana, p.BrandID, maria.Code); err != nil {
		t.Fatal(err)
	}
	want(t, f.work(t), "delete")
	if f.jobs(t) != 0 || !slices.Equal(f.google.deleted, []string{maria.ID.String()}) {
		t.Fatalf("%d jobs left, deleted %v", f.jobs(t), f.google.deleted)
	}
}

func TestGoogleHearsOfANewDesign(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p, maria := f.saved(t, nil)
	for range cardsPerSecond {
		_, token := f.join(t, p, "Ioana")
		if _, err := f.wallets.SaveToGoogle(ctx, token); err != nil {
			t.Fatal(err)
		}
	}
	f.join(t, p, "Radu")
	f.google.took()

	// The settings and the images arrive one after another, and count as one.
	p = f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.Style.Background = "#000000" })
	f.clock.advance(2 * time.Second)
	f.give(t, ana, p, models.ImageLogo, pngOf(t, plain(red, 10, 10)), nil)
	want(t, f.work(t))
	// A card that is stamped meanwhile does not wait for the others.
	f.stamp(t, ana, maria, 1)
	want(t, f.work(t), "card")
	if c := f.google.cards[maria.ID.String()]; !strings.HasSuffix(c.PictureURL, "/3/hero-1-of-8.png") {
		t.Fatalf("picture = %s", c.PictureURL)
	}
	f.clock.advance(3 * time.Second)
	want(t, f.work(t), append([]string{"program"}, slices.Repeat([]string{"card"}, cardsPerSecond)...)...)
	if class := f.google.programs[p.ID.String()]; class.Background != "#000000" || !strings.HasSuffix(class.LogoURL, "/3/logo.png") {
		t.Fatalf("program = %+v", class)
	}
	f.clock.advance(time.Second)
	want(t, f.work(t))
	if f.jobs(t) != 0 {
		t.Fatalf("%d jobs are left", f.jobs(t))
	}

	// Pausing shows nowhere on the cards.
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.Style.Background, in.Status = "#000000", models.StatusPaused })
	if f.jobs(t) != 0 {
		t.Fatal("Google would hear of a pause")
	}
	// A new name of the brand does, but only on a card without its own.
	rename := func(name string) {
		f.clock.advance(time.Minute)
		f.apply(t, brandEvent(t, events.TypeBrandUpdated, events.BrandData{BrandID: p.BrandID, Name: name, OwnerID: ana.ID, UpdatedAt: f.clock.now()}))
		f.clock.advance(time.Minute)
	}
	rename("Westwind")
	if got := f.work(t); len(got) != cardsPerSecond+2 || f.google.programs[p.ID.String()].Brand != "Westwind" {
		t.Fatalf("Google was sent %q, brand %q", got, f.google.programs[p.ID.String()].Brand)
	}
	rename("Westwind")
	want(t, f.work(t))
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.DisplayName, in.Status = &[]string{"West"}[0], models.StatusActive })
	f.clock.advance(time.Minute)
	f.work(t)
	rename("Eastwind")
	want(t, f.work(t))
}

func TestGoogleHearsOfAProgramOnceItIsActive(t *testing.T) {
	f := newFixture(t)
	ana, p := f.shop(t, func(in *ProgramInput) { in.Status = models.StatusDraft })
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.Status, in.Name = models.StatusDraft, "Tea card" })
	if f.jobs(t) != 0 {
		t.Fatal("Google would hear of a draft, whose pictures nobody can load")
	}
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.Name = "Tea card" })
	f.clock.advance(settleTime)
	want(t, f.work(t), "program")
}

func TestChangesWhileGoogleIsTold(t *testing.T) {
	f := newFixture(t)
	ana, _, maria := f.saved(t, nil)
	f.stamp(t, ana, maria, 1)
	once := sync.OnceFunc(func() {
		// Another worker leaves the card alone while this one is busy with it.
		f.stamp(t, ana, maria, 1)
		if f.worker().RunNext(context.Background()) {
			t.Error("two workers told Google of one card at a time")
		}
	})
	f.google.during = func(string) { once() }
	want(t, f.work(t), "card", "card")
	if c := f.google.cards[maria.ID.String()]; c.Stamps.Value != "2/8" || f.jobs(t) != 0 {
		t.Fatalf("Google shows %s stamps, %d jobs are left", c.Stamps.Value, f.jobs(t))
	}

	// Stamped at the very moment the customer adds the card.
	_, q := ana, f.google
	p, err := f.programs.Get(context.Background(), ana, maria.BrandID)
	if err != nil {
		t.Fatal(err)
	}
	ioana, token := f.join(t, p, "Ioana")
	stampOnce := sync.OnceFunc(func() { f.stamp(t, ana, ioana, 1) })
	q.during = func(string) { stampOnce() }
	if _, err := f.wallets.SaveToGoogle(context.Background(), token); err != nil {
		t.Fatal(err)
	}
	want(t, f.work(t), "card", "card")
	if c := q.cards[ioana.ID.String()]; c.Stamps.Value != "1/8" {
		t.Fatalf("Google shows %s stamps", c.Stamps.Value)
	}
}

func TestGoogleIsBusy(t *testing.T) {
	f := newFixture(t)
	ana, _, maria := f.saved(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	f.google.refuse = func(string) error { return busy }
	f.stamp(t, ana, maria, 3)
	want(t, f.work(t), "card!")
	want(t, f.work(t))
	f.clock.advance(walletBackoff)
	want(t, f.work(t), "card!")
	f.clock.advance(walletBackoff)
	want(t, f.work(t))
	f.clock.advance(walletBackoff)
	f.google.refuse = nil
	// The customer still hears of the reward, late as it is.
	want(t, f.work(t), "card!")
	if f.jobs(t) != 0 {
		t.Fatal("a job is left")
	}

	// It is not announced any more once it was given.
	f.google.refuse = func(string) error { return errors.New("connection reset") }
	f.claim(t, ana, maria)
	f.stamp(t, ana, maria, 3)
	want(t, f.work(t), "card!")
	f.claim(t, ana, maria)
	f.google.refuse = nil
	f.clock.advance(walletBackoff)
	want(t, f.work(t), "card")
}

func TestGoogleRefuses(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p, maria := f.saved(t, nil)
	problems := func() []models.WalletProblem {
		t.Helper()
		state, err := f.wallets.State(ctx, ana, p.BrandID)
		if err != nil || !state.Configured.Google {
			t.Fatalf("state = %+v, %v", state, err)
		}
		return state.Problems
	}
	if got := problems(); len(got) != 0 {
		t.Fatalf("problems = %+v", got)
	}
	f.google.refuse = func(string) error { return refused }
	f.stamp(t, ana, maria, 1)
	want(t, f.work(t), "card")
	f.clock.advance(24 * time.Hour)
	want(t, f.work(t))
	if got := problems(); !slices.Equal(got, []models.WalletProblem{{Kind: models.JobGoogleObject, Jobs: 1, Error: "Image cannot be loaded."}}) {
		t.Fatalf("problems = %+v", got)
	}
	// The next change of the card is tried, and so is all of it after a restart.
	f.stamp(t, ana, maria, 1)
	want(t, f.work(t), "card")
	f.google.refuse = nil
	if n, err := f.store.Wallet.Revive(ctx, googleKinds, f.clock.now()); err != nil || n != 1 {
		t.Fatalf("revived %d, %v", n, err)
	}
	want(t, f.work(t), "card")
	if got := problems(); len(got) != 0 || f.jobs(t) != 0 {
		t.Fatalf("problems = %+v, %d jobs", got, f.jobs(t))
	}

	// The program cannot be added: the customer is told, and the brand why.
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.Name = "Tea card" })
	f.google.refuse = func(string) error { return refused }
	_, token := f.join(t, p, "Ioana")
	_, err := f.wallets.SaveToGoogle(ctx, token)
	wantErr(t, err, ErrWalletRefused)
	f.google.took()
	want(t, f.work(t), "program")
	if got := problems(); len(got) != 1 || got[0].Kind != models.JobGoogleClass {
		t.Fatalf("problems = %+v", got)
	}
	f.google.refuse = func(string) error { return busy }
	_, err = f.wallets.SaveToGoogle(ctx, token)
	wantErr(t, err, ErrWalletUnavailable)

	_, err = f.wallets.State(ctx, caller(), p.BrandID)
	wantErr(t, err, ErrBrandNotFound)
}

func TestGoogleHearsOfCardsThatGo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p, maria := f.saved(t, nil)
	f.clock.advance(31 * 24 * time.Hour) // never stamped
	if err := f.retention.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	want(t, f.work(t), "delete")
	ioana, token := f.join(t, p, "Ioana")
	if _, err := f.wallets.SaveToGoogle(ctx, token); err != nil {
		t.Fatal(err)
	}
	f.google.took()
	f.apply(t, brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: p.BrandID}))
	want(t, f.work(t), "delete")
	if !slices.Equal(f.google.deleted, []string{maria.ID.String(), ioana.ID.String()}) || f.jobs(t) != 0 {
		t.Fatalf("deleted %v, %d jobs left", f.google.deleted, f.jobs(t))
	}
	_ = ana

	// A job whose card is gone altogether is over.
	if err := f.store.Wallet.Add(ctx, models.WalletJob{Kind: models.JobGoogleObject, TargetID: uuid.New(), RunAfter: f.clock.now()}); err != nil {
		t.Fatal(err)
	}
	want(t, f.work(t))
	if f.jobs(t) != 0 {
		t.Fatal("a job without a card is left")
	}
}

func TestWorkersShareTheJobs(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	const jobs = 40
	for range jobs {
		if err := f.store.Wallet.Add(ctx, models.WalletJob{Kind: models.JobGoogleObject, TargetID: uuid.New(), RunAfter: f.clock.now()}); err != nil {
			t.Fatal(err)
		}
	}
	var mu sync.Mutex
	taken := map[uuid.UUID]int{}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for {
				job, err := f.store.Wallet.Claim(ctx, googleKinds, f.clock.now(), f.clock.now().Add(walletLease))
				if err != nil {
					return
				}
				mu.Lock()
				taken[job.TargetID]++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	for id, n := range taken {
		if n != 1 {
			t.Errorf("job %s was taken %d times", id, n)
		}
	}
	// A worker may skip a row another is reading, so some can be left for the
	// next look, but none is lost.
	for {
		job, err := f.store.Wallet.Claim(ctx, googleKinds, f.clock.now(), f.clock.now().Add(walletLease))
		if err != nil {
			break
		}
		taken[job.TargetID]++
	}
	if len(taken) != jobs {
		t.Fatalf("%d of %d jobs were taken", len(taken), jobs)
	}
	// The jobs of workers that stopped halfway are free after their lease.
	f.clock.advance(walletLease)
	if _, err := f.store.Wallet.Claim(ctx, googleKinds, f.clock.now(), f.clock.now().Add(walletLease)); err != nil {
		t.Fatalf("after the lease: %v", err)
	}
}
