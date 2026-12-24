package services

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/apple"
)

func (f *fixture) passID(card *models.Card) ApplePassID {
	return ApplePassID{PassType: testPassType, Serial: card.ID.String(), Token: f.cards.tokens.Apple(card.ID)}
}

func (f *fixture) register(t *testing.T, device, push string, card *models.Card) bool {
	t.Helper()
	fresh, err := f.wallets.RegisterDevice(context.Background(), device, f.passID(card), push)
	if err != nil {
		t.Fatal(err)
	}
	return fresh
}

// held is a shop whose customer Maria has her card in Apple Wallet on a phone,
// with nothing left to tell.
func (f *fixture) held(t *testing.T, edit func(*ProgramInput)) (Caller, *models.Program, *models.Card) {
	t.Helper()
	ana, p := f.shop(t, edit)
	maria, _ := f.join(t, p, "Maria")
	f.clock.advance(time.Hour)
	if !f.register(t, "phone", "push-1", maria) {
		t.Fatal("the phone was known")
	}
	want(t, f.workApple(t))
	return ana, p, maria
}

func TestApplePass(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) {
		in.StampsRequired, in.Texts.Terms, in.Texts.Contact = 3, "One a day", "Main street 1"
	})
	maria, token := f.join(t, p, "Maria")
	f.stamp(t, ana, maria, 5)
	pass, err := f.wallets.ApplePass(ctx, token)
	if err != nil || string(pass) != "pass "+maria.ID.String() {
		t.Fatalf("pass = %q, %v", pass, err)
	}
	got := f.apple.last
	if got.ServiceURL != "https://cards.example.com/wallet/apple" || got.Brand != "Northwind Coffee" || got.Description != "Coffee card, Northwind Coffee" ||
		got.Background != "#1f6f4a" || got.Text != "#ffffff" || got.Label != "#d9e8df" || got.Scan != "RLX:"+maria.Code || got.Deleted {
		t.Fatalf("card = %+v", got)
	}
	if len(got.Token) < 16 || strings.Contains(token, got.Token) || got.Token == token {
		t.Fatalf("the token of the pass is %q", got.Token)
	}
	if got.Stamps != (apple.Field{Key: "stamps", Label: "Ștampile", Value: "2/3"}) || got.Rewards != (apple.Field{Key: "rewards", Label: "Premii", Value: "1"}) ||
		got.Customer != (apple.Field{Key: "customer", Label: "Nume", Value: "Maria"}) {
		t.Fatalf("fields = %+v %+v %+v", got.Stamps, got.Rewards, got.Customer)
	}
	if !slices.Equal(got.Back, []apple.Field{
		{Key: "earned", Label: "Premii", Value: "Free coffee", Change: "Ai câștigat un premiu: %@"}, {Key: "reward", Label: "La un card plin", Value: "Free coffee"},
		{Key: "terms", Label: "Condiții", Value: "One a day"}, {Key: "contact", Label: "Contact", Value: "Main street 1"},
		{Key: "link1", Label: "Site", Value: "https://northwind.example"},
	}) {
		t.Fatalf("back = %+v", got.Back)
	}
	sizes := map[string][2]int{}
	for name, data := range got.Images {
		size, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		sizes[name] = [2]int{size.Width, size.Height}
	}
	if !maps.Equal(sizes, map[string][2]int{
		"icon.png": {38, 38}, "icon@2x.png": {76, 76}, "icon@3x.png": {114, 114}, "logo.png": {50, 50}, "logo@2x.png": {100, 100}, "logo@3x.png": {150, 150},
		"strip.png": {375, 144}, "strip@2x.png": {750, 288}, "strip@3x.png": {1125, 432},
	}) {
		t.Fatalf("images = %v", sizes)
	}

	_, err = f.wallets.ApplePass(ctx, "nonsense")
	wantErr(t, err, ErrCardNotFound)
	if err := f.cards.DeleteCustomerCard(ctx, token); err != nil {
		t.Fatal(err)
	}
	_, err = f.wallets.ApplePass(ctx, token)
	wantErr(t, err, ErrCardNotFound)
	_, err = NewWalletService(f.store, f.cards.tokens, NewAddresses(""), f.pictures, Wallets{}).ApplePass(ctx, token)
	wantErr(t, err, ErrWalletNotConfigured)
}

func TestAppleRegistrations(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	maria, view := f.join(t, p, "Maria")
	ioana, _ := f.join(t, p, "Ioana")

	good := f.passID(maria)
	for name, id := range map[string]ApplePassID{
		"another type":              {"pass.com.example.other", good.Serial, good.Token},
		"another card":              {good.PassType, ioana.ID.String(), good.Token},
		"no card":                   {good.PassType, "x", good.Token},
		"no token":                  {good.PassType, good.Serial, ""},
		"the token of its web page": {good.PassType, good.Serial, view},
		"a card that never was":     {good.PassType, uuid.Nil.String(), f.cards.tokens.Apple(uuid.Nil)},
	} {
		if _, err := f.wallets.RegisterDevice(ctx, "phone", id, "push-1"); !errors.Is(err, ErrNotApplePass) {
			t.Errorf("%s: register: %v", name, err)
		}
		if _, _, err := f.wallets.UpdatedPass(ctx, id, time.Time{}); !errors.Is(err, ErrNotApplePass) {
			t.Errorf("%s: fetch: %v", name, err)
		}
	}
	if err := f.wallets.UnregisterDevice(ctx, "phone", ApplePassID{good.PassType, good.Serial, "x"}); !errors.Is(err, ErrNotApplePass) {
		t.Errorf("unregister without the token: %v", err)
	}

	// A card that changed a moment ago is asked for again, in case the phone
	// got the one from before.
	if !f.register(t, "phone", "push-1", maria) {
		t.Fatal("a new phone was known")
	}
	want(t, f.workApple(t), "push-1")
	if f.register(t, "phone", "push-2", maria) {
		t.Fatal("a known phone was new")
	}
	f.register(t, "watch", "push-3", maria)
	f.register(t, "phone", "push-2", ioana)
	f.workApple(t)
	f.stamp(t, ana, maria, 1)
	want(t, f.workApple(t), "push-2", "push-3")

	if err := f.wallets.UnregisterDevice(ctx, "phone", good); err != nil {
		t.Fatal(err)
	}
	f.stamp(t, ana, maria, 1)
	want(t, f.workApple(t), "push-3")
	f.stamp(t, ana, ioana, 1)
	want(t, f.workApple(t), "push-2")
	if err := f.wallets.UnregisterDevice(ctx, "watch", good); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, &models.AppleDevice{}, "true"); n != 1 {
		t.Fatalf("%d devices are known, want only the phone", n)
	}
	f.stamp(t, ana, maria, 1)
	if f.count(t, &models.WalletJob{}, "kind = ?", models.JobApplePush) != 0 {
		t.Fatal("a card nobody holds is to be pushed")
	}
}

func TestAppleHearsOfEveryAction(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, _, maria := f.held(t, func(in *ProgramInput) { in.StampsRequired = 3 })

	// The phone asks what changed, then for each card.
	serials, tag, err := f.wallets.ChangedPasses(ctx, "phone", testPassType, "")
	if err != nil || !slices.Equal(serials, []string{maria.ID.String()}) || tag == "" {
		t.Fatalf("changed = %v, %q, %v", serials, tag, err)
	}
	quiet := func() {
		t.Helper()
		if serials, next, err := f.wallets.ChangedPasses(ctx, "phone", testPassType, tag); err != nil || serials != nil || next != "" {
			t.Fatalf("changed = %v, %q, %v, want nothing", serials, next, err)
		}
	}
	quiet()
	update := func(stamps, rewards, announced string) {
		t.Helper()
		f.clock.advance(time.Second)
		want(t, f.workApple(t), "push-1")
		serials, next, err := f.wallets.ChangedPasses(ctx, "phone", testPassType, tag)
		if err != nil || !slices.Equal(serials, []string{maria.ID.String()}) || next <= tag {
			t.Fatalf("changed = %v, %q after %q, %v", serials, next, tag, err)
		}
		tag = next
		pass, _, err := f.wallets.UpdatedPass(ctx, f.passID(maria), time.Time{})
		if err != nil || pass == nil {
			t.Fatalf("pass = %q, %v", pass, err)
		}
		if c := f.apple.last; c.Stamps.Value != stamps || c.Rewards.Value != rewards || c.Back[0].Change != announced {
			t.Fatalf("pass shows %s stamps, %s rewards and announces %q, want %s, %s and %q", c.Stamps.Value, c.Rewards.Value, c.Back[0].Change, stamps, rewards, announced)
		}
		quiet()
	}
	const won = "Ai câștigat un premiu: %@"
	f.stamp(t, ana, maria, 1)
	update("1/3", "0", "")
	f.stamp(t, ana, maria, 2)
	update("3/3", "1", won)
	given := f.claim(t, ana, maria)
	update("0/3", "0", "")
	f.undo(t, ana, maria, given.Event.Event.ID)
	update("3/3", "1", "")
	if err := f.cards.Delete(ctx, ana, maria.BrandID, maria.Code); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(time.Second)
	want(t, f.workApple(t), "push-1")
	if _, _, err := f.wallets.UpdatedPass(ctx, f.passID(maria), time.Time{}); err != nil {
		t.Fatal(err)
	}
	if c := f.apple.last; !c.Deleted || c.Customer.Value != "–" {
		t.Fatalf("a deleted card is %+v", c)
	}

	if serials, _, err := f.wallets.ChangedPasses(ctx, "phone", "pass.com.example.other", ""); err != nil || serials != nil {
		t.Fatalf("another type: %v, %v", serials, err)
	}
	if serials, _, err := f.wallets.ChangedPasses(ctx, "stranger", testPassType, "nonsense"); err != nil || serials != nil {
		t.Fatalf("another device: %v, %v", serials, err)
	}
}

func TestUpdatedPassSince(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, _, maria := f.held(t, nil)
	fetch := func(since time.Time) (bool, time.Time) {
		t.Helper()
		pass, made, err := f.wallets.UpdatedPass(ctx, f.passID(maria), since)
		if err != nil {
			t.Fatal(err)
		}
		return pass != nil, made
	}
	f.clock.advance(300 * time.Millisecond)
	fresh, made := fetch(time.Time{})
	if !fresh || made.Nanosecond() != 0 {
		t.Fatalf("fresh %v, made %s", fresh, made)
	}
	if fresh, _ := fetch(made); fresh {
		t.Fatal("the same card was sent again")
	}
	// Changed in the second it was fetched in: the date cannot tell, so it is
	// sent again.
	f.clock.advance(300 * time.Millisecond)
	f.stamp(t, ana, maria, 1)
	fresh, made = fetch(made)
	if !fresh {
		t.Fatal("a change was missed")
	}
	f.clock.advance(time.Second)
	if fresh, made = fetch(made); !fresh {
		t.Fatal("the date cannot tell whether the phone has the change")
	}
	if fresh, _ = fetch(made); fresh {
		t.Fatal("the same card was sent again")
	}
}

func TestAppleHearsOfANewDesign(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p, maria := f.held(t, nil)
	f.join(t, p, "Radu") // on no phone
	f.change(t, ana, p.BrandID, func(in *ProgramInput) { in.Style.Background = "#000000" })
	want(t, f.workApple(t))
	f.clock.advance(settleTime)
	want(t, f.workApple(t), "push-1")
	if _, _, err := f.wallets.UpdatedPass(ctx, f.passID(maria), time.Time{}); err != nil || f.apple.last.Background != "#000000" {
		t.Fatalf("background = %s, %v", f.apple.last.Background, err)
	}

	_, tag, err := f.wallets.ChangedPasses(ctx, "phone", testPassType, "")
	if err != nil {
		t.Fatal(err)
	}
	f.clock.advance(time.Minute)
	f.apply(t, brandEvent(t, events.TypeBrandUpdated, events.BrandData{BrandID: p.BrandID, Name: "Westwind", OwnerID: ana.ID, UpdatedAt: f.clock.now()}))
	f.clock.advance(settleTime)
	want(t, f.workApple(t), "push-1")
	if serials, _, err := f.wallets.ChangedPasses(ctx, "phone", testPassType, tag); err != nil || len(serials) != 1 {
		t.Fatalf("changed = %v, %v", serials, err)
	}
	f.clock.advance(time.Minute)
	f.apply(t, brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: p.BrandID}))
	want(t, f.workApple(t), "push-1")
	if _, _, err := f.wallets.UpdatedPass(ctx, f.passID(maria), time.Time{}); err != nil || !f.apple.last.Deleted || f.apple.last.Brand != "Coffee card" {
		t.Fatalf("card of a deleted brand = %+v, %v", f.apple.last, err)
	}
}

func TestDevicesGoWithTheirLastCard(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p, maria := f.held(t, nil)
	ioana, _ := f.join(t, p, "Ioana")
	f.register(t, "watch", "push-2", maria)
	f.register(t, "watch", "push-2", ioana)
	if err := f.cards.Delete(ctx, ana, p.BrandID, maria.Code); err != nil {
		t.Fatal(err)
	}
	known := func(want ...string) {
		t.Helper()
		if err := f.retention.Sweep(ctx); err != nil {
			t.Fatal(err)
		}
		var ids []string
		if err := f.db.Model(&models.AppleDevice{}).Order("id").Pluck("id", &ids).Error; err != nil || !slices.Equal(ids, want) {
			t.Fatalf("known devices = %v, %v, want %v", ids, err, want)
		}
	}
	known("phone", "watch")
	f.stamp(t, ana, ioana, 1)
	f.clock.advance(31 * 24 * time.Hour)
	known("watch")
}

func TestPushesThatFail(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p, maria := f.held(t, nil)
	f.clock.advance(time.Hour)
	f.register(t, "watch", "push-2", maria)

	// The phone is gone. The watch still hears of it.
	f.apple.refuse = func(token string) error {
		if token == "push-1" {
			return apple.ErrGone
		}
		return nil
	}
	f.stamp(t, ana, maria, 1)
	want(t, f.workApple(t), "push-1", "push-2")
	f.stamp(t, ana, maria, 1)
	want(t, f.workApple(t), "push-2")
	if f.count(t, &models.WalletJob{}, "kind = ?", models.JobApplePush) != 0 {
		t.Fatal("a job is left")
	}

	f.apple.refuse = func(string) error { return &apple.PushError{Status: 503, Reason: "ServiceUnavailable"} }
	f.stamp(t, ana, maria, 1)
	want(t, f.workApple(t), "push-2")
	f.clock.advance(walletBackoff)
	f.apple.refuse = func(string) error { return &apple.PushError{Status: 403, Reason: "BadCertificate"} }
	want(t, f.workApple(t), "push-2")
	f.clock.advance(time.Hour)
	want(t, f.workApple(t))
	state, err := f.wallets.State(ctx, ana, p.BrandID)
	if err != nil || !state.AppleExpires.Equal(f.apple.Expires()) || !slices.Equal(state.Problems, []models.WalletProblem{{Kind: models.JobApplePush, Jobs: 1, Error: "BadCertificate"}}) {
		t.Fatalf("state = %+v, %v", state, err)
	}
}

func TestMessagesFromAppleAreLimited(t *testing.T) {
	var logs bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	defer slog.SetDefault(before)
	s := NewWalletService(nil, nil, NewAddresses(""), nil, Wallets{})
	s.LogApple([]string{strings.Repeat("ă", 2000)})
	if n := logs.Len(); n > 700 {
		t.Fatalf("a long message took %d bytes", n)
	}
	for range 100 {
		s.LogApple([]string{"a", "b"})
	}
	if n := strings.Count(logs.String(), "\n"); n != maxAppleLogs {
		t.Fatalf("%d messages were logged, want %d", n, maxAppleLogs)
	}
}
