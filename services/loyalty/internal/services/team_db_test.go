package services

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

var firstPage = repositories.Page{Page: 1, PerPage: 20}

// invite makes a link for a phone and returns the code in it.
func (f *fixture) invite(t *testing.T, owner Caller, brand uuid.UUID, name string) (*models.TeamDevice, string) {
	t.Helper()
	device, link, err := f.team.Invite(context.Background(), owner, brand, name)
	if err != nil {
		t.Fatal(err)
	}
	code, ok := strings.CutPrefix(link, "https://cards.example.com/scan/")
	if !ok || len(code) < 40 {
		t.Fatalf("link = %q", link)
	}
	return device, code
}

// phone makes a phone of the team and returns who it acts as, and its token.
func (f *fixture) phone(t *testing.T, owner Caller, brand uuid.UUID, name string) (Caller, string) {
	t.Helper()
	_, code := f.invite(t, owner, brand, name)
	token, err := f.team.Join(context.Background(), code)
	if err != nil {
		t.Fatal(err)
	}
	device, err := f.team.Authenticate(context.Background(), token)
	if err != nil {
		t.Fatal(err)
	}
	return DeviceCaller(device), token
}

func TestInvitesWorkOnceAndNotForLong(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	device, code := f.invite(t, ana, p.BrandID, "  Ioana  de la bar ")
	if device.Name != "Ioana de la bar" || !device.InviteExpiresAt.Equal(f.clock.now().Add(15*time.Minute)) {
		t.Fatalf("device = %+v", device)
	}
	if _, err := f.team.Authenticate(ctx, code); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("the code of a link works as a token: %v", err)
	}
	// Two taps on the link, or two phones: one of them gets in.
	var wg sync.WaitGroup
	tokens, errs := make([]string, 4), make([]error, 4)
	for i := range tokens {
		wg.Go(func() { tokens[i], errs[i] = f.team.Join(ctx, code) })
	}
	wg.Wait()
	joined := ""
	for i, err := range errs {
		if err == nil && joined == "" {
			joined = tokens[i]
		} else if !errors.Is(err, ErrInviteNotFound) {
			t.Errorf("another phone got in: %v", err)
		}
	}
	if _, err := f.team.Authenticate(ctx, joined); err != nil {
		t.Fatal(err)
	}
	// Neither the code nor the token can be read from the database.
	var stored models.TeamDevice
	if err := f.db.First(&stored, "id = ?", device.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.InviteHash != nil || len(stored.TokenHash) != 32 || strings.Contains(string(stored.TokenHash), joined) {
		t.Fatalf("stored = %+v", stored)
	}

	_, late := f.invite(t, ana, p.BrandID, "Radu")
	f.clock.advance(15 * time.Minute)
	if _, err := f.team.Join(ctx, late); !errors.Is(err, ErrInviteNotFound) {
		t.Fatalf("a link that ran out: %v", err)
	}
	taken, back := f.invite(t, ana, p.BrandID, "Dan")
	if err := f.team.Remove(ctx, ana, p.BrandID, taken.ID); err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{back, "", "nonsense"} {
		if _, err := f.team.Join(ctx, code); !errors.Is(err, ErrInviteNotFound) {
			t.Fatalf("%q: %v", code, err)
		}
	}
	// Links nobody opened are forgotten, phones are not.
	if err := f.retention.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(time.Second)
	if err := f.retention.Sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, &models.TeamDevice{}, "true"); n != 1 {
		t.Fatalf("%d phones are stored", n)
	}
}

func TestWhatAPhoneOfTheTeamCanDo(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, func(in *ProgramInput) { in.StampsRequired = 3 })
	maria, _ := f.join(t, p, "Maria")
	bar, _ := f.phone(t, ana, p.BrandID, "Bar")
	door, _ := f.phone(t, ana, p.BrandID, "Door")

	details, err := f.cards.Get(ctx, bar, p.BrandID, maria.Code)
	if err != nil || details.Card.FirstName != "Maria" {
		t.Fatalf("card = %+v, %v", details, err)
	}
	f.stamp(t, bar, maria, 3)
	given := f.claim(t, bar, maria)
	f.undo(t, bar, maria, given.Event.Event.ID)
	given = f.claim(t, bar, maria)
	_, err = f.cards.Undo(ctx, door, p.BrandID, given.Event.Event.ID)
	wantErr(t, err, ErrNotYours)
	byAna := f.stamp(t, ana, maria, 1)
	_, err = f.cards.Undo(ctx, bar, p.BrandID, byAna.Event.Event.ID)
	wantErr(t, err, ErrNotYours)
	// A member may undo what a phone did.
	byDoor := f.stamp(t, door, maria, 1)
	f.undo(t, ana, maria, byDoor.Event.Event.ID)

	// The history knows the phones by name. They do not see it.
	details, err = f.cards.Get(ctx, ana, p.BrandID, maria.Code)
	if err != nil || len(details.Phones) != 2 || details.Phones[bar.ID] != "Bar" || details.Phones[door.ID] != "Door" {
		t.Fatalf("phones = %v, %v", details.Phones, err)
	}
	if details, err := f.cards.Get(ctx, bar, p.BrandID, maria.Code); err != nil || details.Events != nil || details.Phones != nil {
		t.Fatalf("a phone sees %+v, %v", details, err)
	}

	// Nothing else, at its brand or at another.
	other, q := f.shop(t, nil)
	vlad, _ := f.join(t, q, "Vlad")
	for name, err := range map[string]error{
		"see the program":        second(f.programs.Get(ctx, bar, p.BrandID)),
		"see the numbers":        second(f.programs.Stats(ctx, bar, p.BrandID)),
		"list the customers":     third(f.cards.List(ctx, bar, p.BrandID, "", "", firstPage)),
		"delete a card":          f.cards.Delete(ctx, bar, p.BrandID, maria.Code),
		"see the images":         second(f.pictures.Image(ctx, bar, p.BrandID, models.ImageLogo)),
		"change the images":      second(f.pictures.RemoveImage(ctx, bar, p.BrandID, models.ImageLogo, 1)),
		"see the wallets":        second(f.wallets.State(ctx, bar, p.BrandID)),
		"see the phones":         third(f.team.List(ctx, bar, p.BrandID, firstPage)),
		"add a phone":            third(f.team.Invite(ctx, bar, p.BrandID, "Mine")),
		"remove a phone":         f.team.Remove(ctx, bar, p.BrandID, door.ID),
		"see another's card":     second(f.cards.Get(ctx, bar, q.BrandID, vlad.Code)),
		"stamp at another brand": second(f.cards.Stamp(ctx, bar, q.BrandID, vlad.Code, uuid.New(), 1)),
	} {
		if !errors.Is(err, ErrBrandNotFound) {
			t.Errorf("a phone could %s: %v", name, err)
		}
	}
	in := coffee()
	in.Version = 1
	if _, _, err := f.programs.Save(ctx, bar, p.BrandID, in); !errors.Is(err, ErrBrandNotFound) {
		t.Errorf("a phone could change the program: %v", err)
	}
	// Another brand's card is not found at its own either.
	_, err = f.cards.Get(ctx, bar, p.BrandID, vlad.Code)
	wantErr(t, err, ErrCardNotFound)
	_ = other
}

func second[A any](_ A, err error) error        { return err }
func third[A, B any](_ A, _ B, err error) error { return err }

func TestWhoManagesThePhones(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, ben, cleo, dan := caller(), caller(), caller(), caller()
	root := Caller{ID: uuid.New(), Admin: true}
	brand := f.brand(t, "Northwind Coffee", ana, map[Caller]string{ben: models.RoleEditor, cleo: models.RoleViewer})
	_, _, err := f.team.Invite(ctx, ana, brand, "Bar")
	wantErr(t, err, ErrProgramNotFound)
	f.program(t, ana, brand, nil)
	bar, _ := f.phone(t, ana, brand, "Bar")
	for name, tt := range map[string]struct {
		by   Caller
		want error
	}{"owner": {ana, nil}, "admin": {root, nil}, "editor": {ben, ErrForbidden}, "viewer": {cleo, ErrForbidden}, "outsider": {dan, ErrBrandNotFound}} {
		_, _, err := f.team.Invite(ctx, tt.by, brand, "Phone")
		if !errors.Is(err, tt.want) {
			t.Errorf("%s invites: %v", name, err)
		}
		if _, _, err := f.team.List(ctx, tt.by, brand, firstPage); !errors.Is(err, tt.want) {
			t.Errorf("%s lists: %v", name, err)
		}
		if tt.want != nil {
			if err := f.team.Remove(ctx, tt.by, brand, bar.ID); !errors.Is(err, tt.want) {
				t.Errorf("%s removes: %v", name, err)
			}
		}
	}
	// Another brand's owner cannot reach it.
	eve, q := f.shop(t, nil)
	wantErr(t, f.team.Remove(ctx, eve, q.BrandID, bar.ID), ErrDeviceNotFound)
	wantErr(t, f.team.Remove(ctx, eve, brand, bar.ID), ErrBrandNotFound)
}

func TestRemovedPhones(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	maria, _ := f.join(t, p, "Maria")
	bar, token := f.phone(t, ana, p.BrandID, "Bar")
	_, own := f.phone(t, ana, p.BrandID, "Door")
	f.stamp(t, bar, maria, 1)

	list := func() []models.TeamDevice {
		t.Helper()
		devices, total, err := f.team.List(ctx, ana, p.BrandID, firstPage)
		if err != nil || int(total) != len(devices) {
			t.Fatalf("%d of %d, %v", len(devices), total, err)
		}
		return devices
	}
	joined := f.clock.now()
	f.clock.advance(30 * time.Second)
	if _, err := f.team.Authenticate(ctx, token); err != nil {
		t.Fatal(err)
	}
	if devices := list(); len(devices) != 2 || !devices[1].LastUsedAt.Equal(joined) {
		t.Fatalf("devices = %+v", devices)
	}
	f.clock.advance(time.Hour)
	if _, err := f.team.Authenticate(ctx, token); err != nil {
		t.Fatal(err)
	}
	if devices := list(); !devices[1].LastUsedAt.Equal(f.clock.now()) {
		t.Fatalf("last used at %s", devices[1].LastUsedAt)
	}

	if err := f.team.Remove(ctx, ana, p.BrandID, bar.ID); err != nil {
		t.Fatal(err)
	}
	wantErr(t, f.team.Remove(ctx, ana, p.BrandID, bar.ID), ErrDeviceNotFound)
	_, err := f.team.Authenticate(ctx, token)
	wantErr(t, err, ErrInvalidToken)
	if devices := list(); len(devices) != 1 {
		t.Fatalf("devices = %+v", devices)
	}
	// What it did keeps its name.
	if details, err := f.cards.Get(ctx, ana, p.BrandID, maria.Code); err != nil || details.Phones[bar.ID] != "Bar" {
		t.Fatalf("phones = %v, %v", details.Phones, err)
	}

	door, err := f.team.Authenticate(ctx, own)
	if err != nil {
		t.Fatal(err)
	}
	if phone, err := f.team.Phone(ctx, door); err != nil || phone.Brand != "Northwind Coffee" || phone.Device.Name != "Door" || phone.Program.Status != models.StatusActive {
		t.Fatalf("phone = %+v, %v", phone, err)
	}
	if err := f.team.Leave(ctx, door); err != nil {
		t.Fatal(err)
	}
	_, err = f.team.Authenticate(ctx, own)
	wantErr(t, err, ErrInvalidToken)

	_, last := f.phone(t, ana, p.BrandID, "Last")
	f.apply(t, brandEvent(t, events.TypeBrandDeleted, events.BrandDeletedData{BrandID: p.BrandID}))
	_, err = f.team.Authenticate(ctx, last)
	wantErr(t, err, ErrInvalidToken)
	if n := f.count(t, &models.TeamDevice{}, "true"); n != 0 {
		t.Fatalf("%d phones of a deleted brand are left", n)
	}
}

func TestTooManyPhones(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	for range maxTeamDevices {
		f.invite(t, ana, p.BrandID, "Phone")
	}
	_, _, err := f.team.Invite(ctx, ana, p.BrandID, "One more")
	wantErr(t, err, ErrTooManyDevices)
	f.clock.advance(inviteTime)
	f.invite(t, ana, p.BrandID, "Links that ran out do not count")
}
