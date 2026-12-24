package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/database/databasetest"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/events"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/storage"
)

// The tests in the *_db_test.go files run against a real PostgreSQL database
// and are skipped unless TEST_DATABASE_URL is set (see databasetest).

// clock is the time the services see. It moves only when a test moves it.
type clock struct {
	mu sync.Mutex
	at time.Time
}

func (c *clock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *clock) set(at time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = at.UTC()
}

func (c *clock) advance(d time.Duration) { c.set(c.now().Add(d)) }

type fixture struct {
	db        *gorm.DB
	store     *repositories.Store
	files     *storage.Files
	dir       string // where files keeps them
	programs  *ProgramService
	pictures  *PictureService
	cards     *CardService
	sync      *BrandSync
	retention *Retention
	google    *fakeGoogle
	apple     *fakeApple
	wallets   *WalletService
	team      *TeamService
	clock     *clock
	joined    int
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	db := databasetest.Open(t)
	store := repositories.NewStore(db)
	dir := t.TempDir()
	files, err := storage.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	tokens := NewCardTokens("card-secret-0123456789abcdef0123456789")
	connected := Wallets{Google: newFakeGoogle(), Apple: newFakeApple()}
	queue := connected.Queue()
	pictures := NewPictureService(store, files, queue)
	f := &fixture{
		db:        db,
		store:     store,
		files:     files,
		dir:       dir,
		google:    connected.Google.(*fakeGoogle),
		apple:     connected.Apple.(*fakeApple),
		wallets:   NewWalletService(store, tokens, NewAddresses("https://cards.example.com"), pictures, connected),
		team:      NewTeamService(store, NewAddresses("https://cards.example.com")),
		programs:  NewProgramService(store, queue),
		pictures:  pictures,
		cards:     NewCardService(store, tokens, queue),
		sync:      NewBrandSync(store, queue),
		retention: NewRetention(store, files, queue),
		clock:     &clock{at: time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)},
	}
	f.programs.now, f.pictures.now, f.cards.now, f.sync.now, f.retention.now, f.wallets.now, f.team.now =
		f.clock.now, f.clock.now, f.clock.now, f.clock.now, f.clock.now, f.clock.now, f.clock.now
	return f
}

func brandEvent(t *testing.T, eventType string, data any) events.Incoming {
	t.Helper()
	raw, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	return events.Incoming{ID: uuid.Must(uuid.NewV7()), Type: eventType, OccurredAt: time.Now().UTC(), Data: raw}
}

func (f *fixture) apply(t *testing.T, evs ...events.Incoming) {
	t.Helper()
	for _, e := range evs {
		if err := f.sync.HandleBrandEvent(context.Background(), e); err != nil {
			t.Fatalf("apply %s: %v", e.Type, err)
		}
	}
}

// brand makes a brand known the way the brands events do, with its owner
// and the given collaborators.
func (f *fixture) brand(t *testing.T, name string, owner Caller, members map[Caller]string) uuid.UUID {
	t.Helper()
	id := uuid.Must(uuid.NewV7())
	f.apply(t, brandEvent(t, events.TypeBrandCreated, events.BrandData{BrandID: id, Name: name, OwnerID: owner.ID, UpdatedAt: f.clock.now()}))
	for c, role := range members {
		f.apply(t, brandEvent(t, events.TypeCollaboratorAdded, events.CollaboratorData{BrandID: id, UserID: c.ID, Role: role}))
	}
	return id
}

// coffee is a valid active program: eight stamps for a coffee, as many a day
// as the customer likes.
func coffee() ProgramInput {
	return ProgramInput{
		Status:         models.StatusActive,
		Name:           "Coffee card",
		Reward:         "Free coffee",
		StampsRequired: 8,
		Timezone:       "Europe/Bucharest",
		Locale:         "ro",
		Style: models.Style{
			Version: 1, Background: "#1f6f4a", Text: "#ffffff", Label: "#d9e8df", Stamp: "#f2c14e", Empty: "#2e8560",
			Overlay: "#000000", OverlayOpacity: 20, LogoBackground: "#1f6f4a", Backdrop: "color", StampMark: "icon", Icon: "coffee",
			Shape: "circle", EmptySlot: "outline", Rows: "auto", Align: "center", Size: 80,
		},
		Texts: models.Texts{
			Version: 1, StampsLabel: "Ștampile", RewardsLabel: "Premii", RewardMessage: "Ai câștigat un premiu",
			Links: []models.Link{{Label: "Site", URL: "https://northwind.example"}},
		},
	}
}

func intPtr(n int) *int { return &n }

// program makes the brand's program, coffee() unless edit changes it.
func (f *fixture) program(t *testing.T, owner Caller, brandID uuid.UUID, edit func(*ProgramInput)) *models.Program {
	t.Helper()
	in := coffee()
	if edit != nil {
		edit(&in)
	}
	p, created, err := f.programs.Save(context.Background(), owner, brandID, in)
	if err != nil || !created {
		t.Fatalf("create program: created %v, %v", created, err)
	}
	return p
}

// change saves the program again with edit applied to coffee().
func (f *fixture) change(t *testing.T, owner Caller, brandID uuid.UUID, edit func(*ProgramInput)) *models.Program {
	t.Helper()
	current, err := f.store.Programs.FindByBrand(context.Background(), brandID)
	if err != nil {
		t.Fatal(err)
	}
	in := coffee()
	edit(&in)
	in.Version = current.Version
	p, created, err := f.programs.Save(context.Background(), owner, brandID, in)
	if err != nil || created {
		t.Fatalf("change program: created %v, %v", created, err)
	}
	return p
}

// shop is a brand with an active program and its owner.
func (f *fixture) shop(t *testing.T, edit func(*ProgramInput)) (Caller, *models.Program) {
	t.Helper()
	owner := caller()
	return owner, f.program(t, owner, f.brand(t, "Northwind Coffee", owner, nil), edit)
}

// join gives a new customer a card, each from an address of their own.
func (f *fixture) join(t *testing.T, p *models.Program, name string) (*models.Card, string) {
	t.Helper()
	f.joined++
	ip := netip.AddrFrom4([4]byte{10, 0, byte(f.joined >> 8), byte(f.joined)})
	c, token, err := f.cards.Join(context.Background(), p.Slug, name, ip)
	if err != nil {
		t.Fatalf("join as %s: %v", name, err)
	}
	return &c.Card, token
}

func (f *fixture) stamp(t *testing.T, by Caller, card *models.Card, count int) *ActionResult {
	t.Helper()
	r, err := f.cards.Stamp(context.Background(), by, card.BrandID, card.Code, uuid.New(), count)
	if err != nil {
		t.Fatalf("add %d stamps: %v", count, err)
	}
	return r
}

func (f *fixture) claim(t *testing.T, by Caller, card *models.Card) *ActionResult {
	t.Helper()
	r, err := f.cards.Claim(context.Background(), by, card.BrandID, card.Code, uuid.New(), nil)
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	return r
}

func (f *fixture) undo(t *testing.T, by Caller, card *models.Card, event uuid.UUID) *ActionResult {
	t.Helper()
	r, err := f.cards.Undo(context.Background(), by, card.BrandID, event)
	if err != nil {
		t.Fatalf("undo: %v", err)
	}
	return r
}

// row reads a card's row, deleted or not.
func (f *fixture) row(t *testing.T, id uuid.UUID) models.Card {
	t.Helper()
	var card models.Card
	if err := f.db.First(&card, "id = ?", id).Error; err != nil {
		t.Fatalf("read card: %v", err)
	}
	return card
}

func (f *fixture) count(t *testing.T, model any, where string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := f.db.Model(model).Where(where, args...).Count(&n).Error; err != nil {
		t.Fatal(err)
	}
	return n
}

// wantRound checks where a card is: its stamps, what its round needs and
// promises, and the titles of its unused rewards.
func wantRound(t *testing.T, s CardState, stamps, required int, reward string, unused ...string) {
	t.Helper()
	var titles []string
	for _, r := range s.Rewards {
		titles = append(titles, r.Title)
	}
	same := len(titles) == len(unused)
	for i := 0; same && i < len(unused); i++ {
		same = titles[i] == unused[i]
	}
	if s.Card.Stamps != stamps || s.Card.RoundStampsRequired != required || s.Card.RoundReward != reward || !same {
		t.Fatalf("card has %d of %d stamps for %q and rewards %q, want %d of %d for %q and %q",
			s.Card.Stamps, s.Card.RoundStampsRequired, s.Card.RoundReward, titles, stamps, required, reward, unused)
	}
}

// waitForLocks returns once n sessions wait for a lock another one holds. It
// is an error when one of them gets through first, which done tells.
func waitForLocks[T any](f *fixture, n int, done <-chan T) error {
	deadline := time.Now().Add(20 * time.Second)
	for waiting := 0; waiting < n; time.Sleep(5 * time.Millisecond) {
		select {
		case got := <-done:
			return fmt.Errorf("did not wait: %+v", got)
		default:
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%d of %d wait for a lock", waiting, n)
		}
		err := f.db.Raw(`SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func wantErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func caller() Caller { return Caller{ID: uuid.New()} }
