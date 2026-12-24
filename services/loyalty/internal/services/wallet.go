package services

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/band"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/google"
)

const (
	// settleTime is how long a changed program waits before the wallets hear
	// of it. An editor saves its settings and its images one after another,
	// and customers should not see the steps in between.
	settleTime = 5 * time.Second
	// cardsPerSecond is how many cards of a changed program are sent to a
	// wallet each second. Google takes 20 requests a second, and the cards
	// that are being stamped need some of them.
	cardsPerSecond = 8
)

// GoogleWallet is what the service needs of Google Wallet. *google.Client is
// the real one.
type GoogleWallet interface {
	PutProgram(ctx context.Context, program google.Program) error
	PutCard(ctx context.Context, card google.Card, notify bool) error
	DeleteCard(ctx context.Context, cardID, programID string) error
	SaveURL(cardID, programID string) (string, error)
}

// WalletQueue writes down what the wallets still have to be told, in the
// transaction of the change itself, so that nothing is lost and nobody waits
// for a wallet. WalletWorker does the telling. A wallet that is not configured
// gets nothing.
type WalletQueue struct {
	Google, Apple bool
}

// programChanged asks for the program and all its cards to be sent again.
func (q WalletQueue) programChanged(ctx context.Context, tx *repositories.Store, program *models.Program, now time.Time) error {
	if program.Status == models.StatusDraft {
		return nil
	}
	from := now.Add(settleTime)
	if q.Google {
		if err := tx.Wallet.Add(ctx, models.WalletJob{Kind: models.JobGoogleClass, TargetID: program.ID, RunAfter: from}); err != nil {
			return err
		}
		if err := tx.Wallet.AddForCards(ctx, models.JobGoogleObject, program.ID, from, cardsPerSecond); err != nil {
			return err
		}
	}
	if q.Apple {
		return tx.Wallet.AddForCards(ctx, models.JobApplePush, program.ID, from, cardsPerSecond)
	}
	return nil
}

// cardsChanged asks for cards to be sent again, deleted ones too. earned is
// true when the change earned a reward, which the customer should hear about.
func (q WalletQueue) cardsChanged(ctx context.Context, tx *repositories.Store, cards []models.Card, earned bool, now time.Time) error {
	var jobs []models.WalletJob
	var ids []uuid.UUID
	for _, card := range cards {
		if q.Google && card.GoogleSaved {
			jobs = append(jobs, models.WalletJob{Kind: models.JobGoogleObject, TargetID: card.ID, Notify: earned, RunAfter: now})
		}
		if q.Apple {
			ids = append(ids, card.ID)
		}
	}
	held, err := tx.Apple.Hold(ctx, ids)
	if err != nil {
		return err
	}
	for id := range held {
		jobs = append(jobs, models.WalletJob{Kind: models.JobApplePush, TargetID: id, RunAfter: now})
	}
	return tx.Wallet.Add(ctx, jobs...)
}

// walletWords are what the service itself writes on the cards in the wallets.
type walletWords struct {
	customer, terms, contact, fullCard, noRewards string
	// stamps says how far a round is: so many of so many stamps.
	stamps string
}

var walletTexts = map[string]walletWords{
	"ro": {"Nume", "Condiții", "Contact", "La un card plin", "Niciunul", "%d din %d ștampile"},
	"en": {"Name", "Terms", "Contact", "A full card earns", "None yet", "%d of %d stamps"},
}

// scanPrefix tells the QR code of a card from any other. The web app reads and
// writes the same.
const scanPrefix = "RLX:"

// writtenCode is a card's code the way people read it, in two halves.
func writtenCode(code string) string { return code[:4] + " " + code[4:] }

// walletCard is a card with all that a wallet shows of it.
type walletCard struct {
	card    models.Card
	program models.Program
	brand   string
	rewards []models.CardReward
}

// filled is how many places of the card show a stamp.
func (w *walletCard) filled() int {
	return band.Filled(w.card.Stamps, w.card.RoundStampsRequired, len(w.rewards) > 0)
}

func (a Addresses) googleProgram(p *models.Program, brand string) google.Program {
	words := walletTexts[p.Locale]
	out := google.Program{
		ID: p.ID.String(), Brand: brand, Name: p.Name, Language: p.Locale,
		LogoURL: a.Picture(p.Slug, p.DesignVersion, PictureLogo), Background: p.Style.Background, CustomerLabel: words.customer,
	}
	if p.Texts.Terms != "" {
		out.Texts = append(out.Texts, google.Text{ID: "terms", Title: words.terms, Body: p.Texts.Terms})
	}
	if p.Texts.Contact != "" {
		out.Texts = append(out.Texts, google.Text{ID: "contact", Title: words.contact, Body: p.Texts.Contact})
	}
	for _, link := range p.Texts.Links {
		out.Links = append(out.Links, google.Link{Label: link.Label, URL: link.URL})
	}
	return out
}

func (a Addresses) googleCard(w *walletCard) google.Card {
	filled, required := w.filled(), w.card.RoundStampsRequired
	return google.Card{
		ID: w.card.ID.String(), ProgramID: w.program.ID.String(),
		Scan: scanPrefix + w.card.Code, Code: writtenCode(w.card.Code), Customer: w.card.FirstName,
		Stamps:      google.Count{Label: w.program.Texts.StampsLabel, Value: fmt.Sprintf("%d/%d", filled, required)},
		Rewards:     google.Count{Label: w.program.Texts.RewardsLabel, Value: strconv.Itoa(len(w.rewards))},
		PictureURL:  a.Picture(w.program.Slug, w.program.DesignVersion, HeroPicture(filled, required)),
		PictureText: fmt.Sprintf(walletTexts[w.program.Locale].stamps, filled, required),
		Language:    w.program.Locale,
	}
}

// loadWalletCard reads a card for a wallet, deleted or not.
func loadWalletCard(ctx context.Context, store *repositories.Store, id uuid.UUID) (*walletCard, error) {
	card, err := store.Cards.FindAny(ctx, id)
	if err != nil {
		return nil, err
	}
	program, err := store.Programs.FindAny(ctx, card.ProgramID)
	if err != nil {
		return nil, err
	}
	w := &walletCard{card: *card, program: *program, brand: program.Name}
	if card.DeletedAt != nil {
		return w, nil // its brand may be gone as well
	}
	if w.brand, err = brandName(ctx, store, program); err != nil {
		return nil, err
	}
	w.rewards, err = store.Rewards.Unused(ctx, id)
	return w, err
}

// Wallets are the phones' wallets that cards can be added to. One that is not
// configured is nil.
type Wallets struct {
	Google GoogleWallet
	Apple  AppleWallet
}

// Queue is what the other services write their changes down with.
func (w Wallets) Queue() WalletQueue {
	return WalletQueue{Google: w.Google != nil, Apple: w.Apple != nil}
}

// WalletState is how the wallets do with the cards of a program.
type WalletState struct {
	Configured WalletQueue
	// Problems are why some of the last changes did not get through.
	Problems []models.WalletProblem
	// AppleExpires is when the certificate for Apple Wallet stops working. It
	// is zero without one.
	AppleExpires time.Time
}

// WalletService adds cards to the phones' wallets and says how the wallets do.
type WalletService struct {
	store     *repositories.Store
	tokens    *CardTokens
	addresses Addresses
	pictures  *PictureService
	Wallets
	saves  *limiter // additions to Google Wallet, per card
	logged *limiter // messages from Apple Wallet
	now    func() time.Time

	// sent holds what Google was last sent of each program by this process, so
	// that a customer does not wait for it to be sent again.
	mu   sync.Mutex
	sent map[uuid.UUID]string
}

// NewWalletService builds the service.
func NewWalletService(store *repositories.Store, tokens *CardTokens, addresses Addresses, pictures *PictureService, wallets Wallets) *WalletService {
	return &WalletService{
		store: store, tokens: tokens, addresses: addresses, pictures: pictures, Wallets: wallets,
		saves: newLimiter(maxGoogleSaves, googleSavesPeriod), logged: newLimiter(maxAppleLogs, appleLogsPeriod), now: utcNow, sent: map[uuid.UUID]string{},
	}
}

// State says how the wallets do with the brand's cards. Any member may see it.
func (s *WalletService) State(ctx context.Context, caller Caller, brandID uuid.UUID) (WalletState, error) {
	state := WalletState{Configured: s.Queue()}
	if s.Apple != nil {
		state.AppleExpires = s.Apple.Expires()
	}
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return state, err
	}
	program, err := s.store.Programs.FindByBrand(ctx, brandID)
	if err != nil {
		return state, programErr(err)
	}
	state.Problems, err = s.store.Wallet.Problems(ctx, program.ID)
	return state, err
}

// SaveToGoogle puts the card a token opens into Google Wallet and returns the
// address where the customer saves it to their phone.
func (s *WalletService) SaveToGoogle(ctx context.Context, token string) (string, error) {
	if s.Google == nil {
		return "", ErrWalletNotConfigured
	}
	id, err := s.tokens.ParseView(token)
	if err != nil {
		return "", err
	}
	if !s.saves.hit(id.String(), s.now()) {
		return "", ErrTooManySaves
	}
	// From here on Google is told about every change of the card, so none made
	// while it is being added is missed.
	if err := s.store.Cards.MarkGoogleSaved(ctx, id); err != nil {
		return "", cardErr(err)
	}
	w, err := loadWalletCard(ctx, s.store, id)
	if err != nil {
		return "", cardErr(err)
	}
	if err := s.putProgram(ctx, &w.program, w.brand); err != nil {
		// Sent again by the worker, which keeps the reason for the brand to see.
		if addErr := s.store.Wallet.Add(ctx, models.WalletJob{Kind: models.JobGoogleClass, TargetID: w.program.ID, RunAfter: s.now()}); addErr != nil {
			return "", addErr
		}
		return "", walletErr("google", err, google.Temporary(err))
	}
	if err := s.Google.PutCard(ctx, s.addresses.googleCard(w), false); err != nil {
		return "", walletErr("google", err, google.Temporary(err))
	}
	now, err := loadWalletCard(ctx, s.store, id)
	if err != nil {
		return "", cardErr(err)
	}
	if now.card.Revision != w.card.Revision || now.program.DesignVersion != w.program.DesignVersion {
		// The worker may have sent the newer state before ours arrived.
		if err := s.Queue().cardsChanged(ctx, s.store, []models.Card{now.card}, false, s.now()); err != nil {
			return "", err
		}
	}
	return s.Google.SaveURL(w.card.ID.String(), w.program.ID.String())
}

// putProgram sends the program to Google unless this process has already sent
// it the way it is.
func (s *WalletService) putProgram(ctx context.Context, program *models.Program, brand string) error {
	version := fmt.Sprintf("%d %s", program.DesignVersion, brand)
	s.mu.Lock()
	sent := s.sent[program.ID] == version
	s.mu.Unlock()
	if sent {
		return nil
	}
	if err := s.Google.PutProgram(ctx, s.addresses.googleProgram(program, brand)); err != nil {
		return err
	}
	s.mu.Lock()
	s.sent[program.ID] = version
	s.mu.Unlock()
	return nil
}

// walletErr logs what went wrong with a wallet and returns what the customer
// is told.
func walletErr(wallet string, err error, passing bool) error {
	slog.Error("a card could not be added to a wallet", "wallet", wallet, "error", err)
	if passing {
		return ErrWalletUnavailable
	}
	return ErrWalletRefused
}

// justEarned reports whether the last thing that happened to the card's
// rewards is that it earned one it still has. The phone then says so. After a
// reward was given, or an action undone, it stays silent.
func justEarned(ctx context.Context, store *repositories.Store, w *walletCard) (bool, error) {
	if len(w.rewards) == 0 {
		return false, nil
	}
	newest, err := store.Events.Recent(ctx, w.card.ID, 1)
	if err != nil || len(newest) == 0 {
		return false, err
	}
	claim, err := store.Rewards.LastClaim(ctx, w.card.ID)
	return announces(newest[0], w.rewards, claim), err
}

// announces is the rule of justEarned: newest is the card's last event, undone
// or not, rewards are its unused ones and claim is the event that gave one
// last, if any did.
func announces(newest models.CardEvent, rewards []models.CardReward, claim *uuid.UUID) bool {
	if len(rewards) == 0 || newest.UndoneAt != nil || newest.Type != models.EventStamp {
		return false
	}
	earned := rewards[len(rewards)-1].EarnedEventID
	// The IDs of events are UUIDv7, so they are in the order of time.
	return claim == nil || bytes.Compare(earned[:], claim[:]) > 0
}
