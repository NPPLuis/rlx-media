// Package models holds the database records of the loyalty service.
package models

import (
	"time"

	"github.com/google/uuid"
)

// Roles a member can hold on a brand, from most to least powerful.
const (
	RoleOwner  = "owner"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

// States of a program.
const (
	// StatusDraft is a program customers cannot see yet.
	StatusDraft = "draft"
	// StatusActive is the only state with new cards and new stamps.
	StatusActive = "active"
	// StatusPaused keeps the cards; earned rewards can still be given.
	StatusPaused = "paused"
)

// Types of card events.
const (
	EventStamp = "stamp"
	EventClaim = "claim"
)

// Program is a brand's loyalty program: its rules and what its card looks
// like. A brand has at most one that is open.
type Program struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID uuid.UUID `gorm:"type:uuid"`
	// Slug names the program in the address on the brand's posters.
	Slug   string
	Status string
	Name   string
	// DisplayName is the brand's name on the card, nil for the name the
	// brand has in rlx media.
	DisplayName    *string
	Reward         string
	StampsRequired int
	// DailyLimit is how many stamps one card can get per calendar day in
	// Timezone, nil for no limit.
	DailyLimit *int
	Timezone   string
	Locale     string
	Style      Style `gorm:"type:jsonb"`
	Texts      Texts `gorm:"type:jsonb"`
	// The images the brand gave the card, as keys of the file store. nil is
	// an image it did not give.
	LogoKey       *string
	StampKey      *string
	EmptyKey      *string
	BackgroundKey *string
	// The design the background image was made from, nil when it was not made
	// from one, and the version the design had then.
	BackgroundDesignID      *uuid.UUID `gorm:"type:uuid"`
	BackgroundDesignVersion *int
	// DesignVersion is bumped by every change that shows on the card,
	// Version by every change.
	DesignVersion int
	Version       int
	CreatedBy     uuid.UUID `gorm:"type:uuid"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	// ClosedAt is set when the program or its brand is deleted.
	ClosedAt *time.Time
}

// Kinds of images a brand can give its card.
const (
	ImageLogo       = "logo"
	ImageStamp      = "stamp"
	ImageEmpty      = "empty"
	ImageBackground = "background"
)

// ImageKey returns the field that holds the key of an image, nil when there
// is no such kind.
func (p *Program) ImageKey(kind string) **string {
	switch kind {
	case ImageLogo:
		return &p.LogoKey
	case ImageStamp:
		return &p.StampKey
	case ImageEmpty:
		return &p.EmptyKey
	case ImageBackground:
		return &p.BackgroundKey
	}
	return nil
}

// ImageKeys returns the keys of all images the program has.
func (p *Program) ImageKeys() []string {
	var keys []string
	for _, key := range []*string{p.LogoKey, p.StampKey, p.EmptyKey, p.BackgroundKey} {
		if key != nil {
			keys = append(keys, *key)
		}
	}
	return keys
}

// ProgramStats counts what happened on the cards of a program that still
// exist.
type ProgramStats struct {
	Cards int64
	// CardsInRound is how many cards have at least one stamp, so they keep
	// the round they are in when the program's rules change.
	CardsInRound   int64
	Stamps         int64
	RewardsEarned  int64
	RewardsClaimed int64
}

// Card is one customer's loyalty card.
type Card struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProgramID uuid.UUID `gorm:"type:uuid"`
	BrandID   uuid.UUID `gorm:"type:uuid"`
	// Code is what the QR code holds. It names the card and grants nothing.
	Code      string
	FirstName string
	Stamps    int
	// RoundStampsRequired and RoundReward are what the customer was promised
	// for the round they are in. The program's current rules apply from the
	// next one.
	RoundStampsRequired int
	RoundReward         string
	// Visits is how many times the card was stamped, however many stamps
	// each time.
	Visits int
	// Revision is bumped by every change of the card.
	Revision int
	// GoogleSaved is true once the customer asked for the card in Google
	// Wallet, which is told about every change from then on.
	GoogleSaved bool
	CreatedAt   time.Time
	// UpdatedAt is when the card was last used. GORM must not set it on its
	// own, or saving a program would make unused cards look used.
	UpdatedAt time.Time `gorm:"autoUpdateTime:false"`
	// DeletedAt is set when the card is deleted. FirstName is empty then.
	DeletedAt *time.Time
}

// CardEvent is one thing a member did to a card, with the state of the card
// before it.
type CardEvent struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	CardID uuid.UUID `gorm:"type:uuid"`
	Type   string
	// Count is how many stamps were added, 1 for a claim.
	Count int
	// ActorID is who did it: the account of a member or a TeamDevice.
	ActorID                 uuid.UUID `gorm:"type:uuid"`
	IdempotencyKey          uuid.UUID `gorm:"type:uuid"`
	UndoneAt                *time.Time
	CreatedAt               time.Time
	PrevStamps              int
	PrevRoundStampsRequired int
	PrevRoundReward         string
	PrevVisits              int
}

// CardReward is a reward a card earned.
type CardReward struct {
	ID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	CardID uuid.UUID `gorm:"type:uuid"`
	// Title is what the round promised, whatever the program says now.
	Title         string
	EarnedEventID uuid.UUID `gorm:"type:uuid"`
	// ClaimedEventID is nil until the reward is given to the customer.
	ClaimedEventID *uuid.UUID `gorm:"type:uuid"`
}

// Kinds of wallet jobs, by what has to be told to whom.
const (
	// JobGoogleClass puts a program into Google Wallet. Its target is the
	// program.
	JobGoogleClass = "google_class"
	// JobGoogleObject puts a card into Google Wallet. Its target is the card.
	JobGoogleObject = "google_object"
	// JobApplePush tells the phones that hold a card in Apple Wallet to fetch
	// it again. Its target is the card.
	JobApplePush = "apple_push"
)

// WalletJob is something a wallet still has to be told. There is one for each
// kind and target: a newer change joins the job that is waiting.
type WalletJob struct {
	Kind     string    `gorm:"primaryKey"`
	TargetID uuid.UUID `gorm:"type:uuid;primaryKey"`
	// Revision counts the changes that joined the job. A worker only ends the
	// job it took when none joined meanwhile.
	Revision int
	// Notify is true when the card earned a reward since the wallet last heard
	// of it.
	Notify   bool
	Attempts int
	RunAfter time.Time
	// LockedUntil is set while a worker is busy with the job.
	LockedUntil *time.Time
	// FailedAt is set when the wallet refused the job for good. LastError says
	// why, in words for the people of the brand.
	FailedAt  *time.Time
	LastError *string
}

// WalletProblem is why some jobs of a kind do not get through.
type WalletProblem struct {
	Kind  string
	Jobs  int64
	Error string
}

// AppleDevice is a phone, watch or computer that holds cards in Apple Wallet.
type AppleDevice struct {
	// ID is the device library identifier Apple Wallet sends. Whoever knows it
	// can ask which cards of the device have changed.
	ID        string `gorm:"primaryKey"`
	PushToken string
	UpdatedAt time.Time
}

// AppleRegistration says that a device holds a card.
type AppleRegistration struct {
	DeviceID string    `gorm:"primaryKey"`
	CardID   uuid.UUID `gorm:"type:uuid;primaryKey"`
}

// TeamDevice is a phone of a brand's team that scans cards without an account.
// It starts as a link that works once, and the phone that opens it gets a
// token.
type TeamDevice struct {
	ID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	BrandID uuid.UUID `gorm:"type:uuid"`
	// Name is who has the phone, for the history of the cards.
	Name string
	// InviteHash and TokenHash are SHA-256 sums: of the code in the link until
	// it is used, and of the phone's token from then until it is removed.
	InviteHash      []byte
	InviteExpiresAt *time.Time
	TokenHash       []byte
	CreatedBy       uuid.UUID `gorm:"type:uuid"`
	CreatedAt       time.Time
	JoinedAt        *time.Time
	LastUsedAt      *time.Time
	RevokedAt       *time.Time
}

// Brand is the local copy of a brand's name from the brands service.
type Brand struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string
	UpdatedAt time.Time
}

// BrandMember is the local copy of a brand membership from the brands
// service. The owner is a member too.
type BrandMember struct {
	BrandID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	Role    string
}

// ProcessedEvent records a consumed event so a redelivery is ignored.
type ProcessedEvent struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey"`
	ProcessedAt time.Time
}
