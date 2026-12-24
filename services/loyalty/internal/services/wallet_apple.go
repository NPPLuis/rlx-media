package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/wallet/apple"
)

// AppleWallet is what the service needs of Apple Wallet: a signer of passes and
// a way to tell the devices that hold one.
type AppleWallet interface {
	PassType() string
	// Expires is when its certificate stops working.
	Expires() time.Time
	Pass(card apple.Card) ([]byte, error)
	Push(ctx context.Context, pushToken string) error
}

// justAdded is how long after a change a card that comes to a device may be
// the one from before it: the customer looks at the card before adding it.
const justAdded = 10 * time.Minute

// ApplePass returns the card a token opens as a file for Apple Wallet.
func (s *WalletService) ApplePass(ctx context.Context, token string) ([]byte, error) {
	if s.Apple == nil {
		return nil, ErrWalletNotConfigured
	}
	id, err := s.tokens.ParseView(token)
	if err != nil {
		return nil, err
	}
	w, err := loadWalletCard(ctx, s.store, id)
	if err != nil {
		return nil, cardErr(err)
	}
	if w.card.DeletedAt != nil {
		return nil, ErrCardNotFound
	}
	return s.pass(ctx, w)
}

func (s *WalletService) pass(ctx context.Context, w *walletCard) ([]byte, error) {
	earned, err := justEarned(ctx, s.store, w)
	if err != nil {
		return nil, err
	}
	card := s.addresses.appleCard(w, earned)
	card.Token = s.tokens.Apple(w.card.ID)
	if card.Images, err = s.pictures.passImages(&w.program, w.filled(), w.card.RoundStampsRequired); err != nil {
		return nil, err
	}
	return s.Apple.Pass(card)
}

// appleCard is what a pass says. earned is true when the phone should say that
// the card earned a reward.
func (a Addresses) appleCard(w *walletCard, earned bool) apple.Card {
	p, words := &w.program, walletTexts[w.program.Locale]
	// Which rewards wait is on the back. The front has only room for how many,
	// and a number would make a poor notification.
	rewards := apple.Field{Key: "earned", Label: p.Texts.RewardsLabel, Value: rewardList(w.rewards)}
	if rewards.Value == "" {
		rewards.Value = words.noRewards
	}
	if earned {
		// Apple puts the field's new value where %@ is, so the brand's own text
		// may hold no other percent sign.
		rewards.Change = strings.ReplaceAll(p.Texts.RewardMessage, "%", "\uff05") + ": %@"
	}
	back := []apple.Field{rewards, {Key: "reward", Label: words.fullCard, Value: w.card.RoundReward}}
	if p.Texts.Terms != "" {
		back = append(back, apple.Field{Key: "terms", Label: words.terms, Value: p.Texts.Terms})
	}
	if p.Texts.Contact != "" {
		back = append(back, apple.Field{Key: "contact", Label: words.contact, Value: p.Texts.Contact})
	}
	for i, link := range p.Texts.Links {
		back = append(back, apple.Field{Key: "link" + strconv.Itoa(i+1), Label: link.Label, Value: link.URL})
	}
	customer := w.card.FirstName
	if customer == "" {
		customer = "–" // a deleted card has no name, and the field needs a value
	}
	return apple.Card{
		Serial: w.card.ID.String(), ServiceURL: a.AppleService(),
		Brand: w.brand, Description: p.Name + ", " + w.brand,
		Background: p.Style.Background, Text: p.Style.Text, Label: p.Style.Label,
		Scan: scanPrefix + w.card.Code, Code: writtenCode(w.card.Code),
		Stamps:   apple.Field{Key: "stamps", Label: p.Texts.StampsLabel, Value: fmt.Sprintf("%d/%d", w.filled(), w.card.RoundStampsRequired)},
		Rewards:  apple.Field{Key: "rewards", Label: p.Texts.RewardsLabel, Value: strconv.Itoa(len(w.rewards))},
		Customer: apple.Field{Key: "customer", Label: words.customer, Value: customer},
		Back:     back,
		Deleted:  w.card.DeletedAt != nil,
	}
}

// rewardList names rewards, the same ones once with their number.
func rewardList(rewards []models.CardReward) string {
	counts := map[string]int{}
	var titles []string
	for _, r := range rewards {
		if counts[r.Title]++; counts[r.Title] == 1 {
			titles = append(titles, r.Title)
		}
	}
	for i, title := range titles {
		if n := counts[title]; n > 1 {
			titles[i] = fmt.Sprintf("%s × %d", title, n)
		}
	}
	return strings.Join(titles, ", ")
}

// ApplePassID names a card the way Apple Wallet does in its requests.
type ApplePassID struct {
	PassType, Serial string
	// Token is what the card proves itself with.
	Token string
}

// appleCardID checks that a request comes from the card it names, which may
// have been deleted.
func (s *WalletService) appleCardID(id ApplePassID) (uuid.UUID, error) {
	if s.Apple == nil {
		return uuid.Nil, ErrWalletNotConfigured
	}
	card, err := uuid.Parse(id.Serial)
	if err != nil || id.PassType != s.Apple.PassType() || !s.tokens.CheckApple(card, id.Token) {
		return uuid.Nil, ErrNotApplePass
	}
	return card, nil
}

// RegisterDevice records that a device holds a card and wants to hear when it
// changes. It reports whether that is new.
func (s *WalletService) RegisterDevice(ctx context.Context, deviceID string, id ApplePassID, pushToken string) (bool, error) {
	cardID, err := s.appleCardID(id)
	if err != nil {
		return false, err
	}
	fresh, now := false, s.now()
	err = s.store.Transaction(ctx, func(tx *repositories.Store) error {
		changed, err := tx.Apple.ChangedAt(ctx, cardID)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrNotApplePass
		}
		if err != nil {
			return err
		}
		if fresh, err = tx.Apple.Register(ctx, &models.AppleDevice{ID: deviceID, PushToken: pushToken, UpdatedAt: now}, cardID); err != nil || !fresh {
			return err
		}
		if now.Sub(changed) > justAdded {
			return nil
		}
		// The card may have been stamped after the device got it and before
		// this, when there was nobody to tell yet.
		return tx.Wallet.Add(ctx, models.WalletJob{Kind: models.JobApplePush, TargetID: cardID, RunAfter: now})
	})
	return fresh, err
}

// UnregisterDevice forgets that a device holds a card.
func (s *WalletService) UnregisterDevice(ctx context.Context, deviceID string, id ApplePassID) error {
	cardID, err := s.appleCardID(id)
	if err != nil {
		return err
	}
	return s.store.Transaction(ctx, func(tx *repositories.Store) error { return tx.Apple.Unregister(ctx, deviceID, cardID) })
}

// ChangedPasses lists the cards of a device that changed since a tag from an
// earlier call, all of them without one, and gives the tag for the next.
func (s *WalletService) ChangedPasses(ctx context.Context, deviceID, passType, since string) (serials []string, tag string, err error) {
	if s.Apple == nil {
		return nil, "", ErrWalletNotConfigured
	}
	if passType != s.Apple.PassType() {
		return nil, "", nil
	}
	var after time.Time
	if n, err := strconv.ParseInt(since, 10, 64); err == nil {
		after = time.UnixMicro(n).UTC()
	}
	changed, err := s.store.Apple.Changed(ctx, deviceID, after)
	if err != nil || len(changed) == 0 {
		return nil, "", err
	}
	for _, card := range changed {
		serials = append(serials, card.ID.String())
	}
	return serials, strconv.FormatInt(changed[0].Changed.UnixMicro(), 10), nil
}

// UpdatedPass returns a card as it is now for a device that holds it. A deleted
// one comes back marked as no longer valid. since is what the device got the
// last time, and there is no pass when nothing changed after that.
func (s *WalletService) UpdatedPass(ctx context.Context, id ApplePassID, since time.Time) (pass []byte, made time.Time, err error) {
	cardID, err := s.appleCardID(id)
	if err != nil {
		return nil, made, err
	}
	// Taken before the card is read. A change in the same second then counts as
	// a later one, and the device rather gets a card twice than misses it.
	made = s.now().Truncate(time.Second)
	changed, err := s.store.Apple.ChangedAt(ctx, cardID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, made, ErrNotApplePass
	}
	if err != nil || changed.Before(since) {
		return nil, made, err
	}
	w, err := loadWalletCard(ctx, s.store, cardID)
	if err != nil {
		return nil, made, err
	}
	pass, err = s.pass(ctx, w)
	return pass, made, err
}

// maxAppleLog is how much of a message from Apple Wallet is logged.
const maxAppleLog = 500

// LogApple logs what Apple Wallet says went wrong on a device.
func (s *WalletService) LogApple(messages []string) {
	for _, message := range messages {
		if !s.logged.hit("apple", s.now()) {
			return
		}
		if len(message) > maxAppleLog {
			message = strings.ToValidUTF8(message[:maxAppleLog], "")
		}
		slog.Warn("a device reports a problem with Apple Wallet", "message", message)
	}
}
