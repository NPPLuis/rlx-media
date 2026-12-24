package services

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

// slugAttempts is how many addresses are tried for a new program. Only the
// first one can realistically be taken; the others end in random characters.
const slugAttempts = 5

// ProgramInput is the whole state of a program, as its editor sends it.
type ProgramInput struct {
	// Version is the version the client last saw, 0 to create the program.
	Version        int
	Status         string
	Name           string
	DisplayName    *string // nil shows the brand's own name
	Reward         string
	StampsRequired int
	DailyLimit     *int // nil means no limit
	Timezone       string
	Locale         string
	Style          models.Style
	Texts          models.Texts
}

// ProgramService manages the loyalty programs of the brands.
type ProgramService struct {
	store   *repositories.Store
	wallets WalletQueue
	now     func() time.Time
}

// NewProgramService builds the service.
func NewProgramService(store *repositories.Store, wallets WalletQueue) *ProgramService {
	return &ProgramService{store: store, wallets: wallets, now: utcNow}
}

// utcNow is the current time at the precision PostgreSQL stores.
func utcNow() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }

// Get returns the brand's program. Any member may.
func (s *ProgramService) Get(ctx context.Context, caller Caller, brandID uuid.UUID) (*models.Program, error) {
	if _, err := access(ctx, s.store, caller, brandID, models.RoleViewer, ErrBrandNotFound); err != nil {
		return nil, err
	}
	program, err := s.store.Programs.FindByBrand(ctx, brandID)
	return program, programErr(err)
}

// Stats counts what happened on the program's cards. Any member may see it.
func (s *ProgramService) Stats(ctx context.Context, caller Caller, brandID uuid.UUID) (*models.ProgramStats, error) {
	program, err := s.Get(ctx, caller, brandID)
	if err != nil {
		return nil, err
	}
	return s.store.Programs.Stats(ctx, program.ID)
}

// Save creates the brand's program or replaces its settings, and reports
// which of the two it did. Editors and owners may. Saving the settings the
// program already has keeps its version.
func (s *ProgramService) Save(ctx context.Context, caller Caller, brandID uuid.UUID, in ProgramInput) (*models.Program, bool, error) {
	in.clean()
	var program *models.Program
	created := false
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := mayEdit(ctx, tx, caller, brandID); err != nil {
			return err
		}
		var err error
		program, err = tx.Programs.FindByBrandForUpdate(ctx, brandID)
		if errors.Is(err, repositories.ErrNotFound) && in.Version == 0 {
			created = true
			if program, err = createProgram(ctx, tx, caller, brandID, in, s.now()); err != nil {
				return err
			}
			return s.wallets.programChanged(ctx, tx, program, s.now())
		}
		if err != nil {
			return programErr(err)
		}
		if program.Version != in.Version {
			return ErrVersionConflict
		}
		return s.update(ctx, tx, program, in, s.now())
	})
	if err != nil {
		return nil, false, err
	}
	return program, created, nil
}

// Delete ends the brand's program, so that it can make another one. Its cards
// go with it and their first names at once. The rows stay until Retention
// removes them, so the wallets can still be told. Only the owner may.
func (s *ProgramService) Delete(ctx context.Context, caller Caller, brandID uuid.UUID, version int) error {
	return s.store.Transaction(ctx, func(tx *repositories.Store) error {
		if _, err := access(ctx, tx, caller, brandID, models.RoleOwner, ErrBrandNotFound); err != nil {
			return err
		}
		// Locked, so that nobody gets a card of it meanwhile.
		program, err := tx.Programs.FindByBrandForUpdate(ctx, brandID)
		if err != nil {
			return programErr(err)
		}
		if program.Version != version {
			return ErrVersionConflict
		}
		return closeProgram(ctx, tx, s.wallets, brandID, s.now())
	})
}

// closeProgram closes the brand's program, if it has one, and deletes its
// cards.
func closeProgram(ctx context.Context, tx *repositories.Store, wallets WalletQueue, brandID uuid.UUID, at time.Time) error {
	if err := tx.Programs.Close(ctx, brandID, at); err != nil {
		return err
	}
	cards, err := tx.Cards.DeleteAllForBrand(ctx, brandID, at)
	if err != nil {
		return err
	}
	return wallets.cardsChanged(ctx, tx, cards, false, at)
}

func createProgram(ctx context.Context, tx *repositories.Store, caller Caller, brandID uuid.UUID, in ProgramInput, now time.Time) (*models.Program, error) {
	// Locked against being deleted meanwhile: closeBrand would miss this
	// program, and nobody would be left to close it.
	brand, err := tx.Brands.FindForShare(ctx, brandID)
	if errors.Is(err, repositories.ErrNotFound) {
		// The brand is gone, or the events told of a member of the brand but
		// not of the brand.
		return nil, ErrBrandNotFound
	}
	if err != nil {
		return nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	program := &models.Program{
		ID:            id,
		BrandID:       brandID,
		DesignVersion: 1,
		Version:       1,
		CreatedBy:     caller.ID,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	in.apply(program)
	for attempt := range slugAttempts {
		program.Slug = slugCandidate(brand.Name, attempt)
		if err := tx.Programs.Create(ctx, program); !errors.Is(err, repositories.ErrDuplicate) {
			return program, err
		}
		// Either the address is taken or someone else has just made this
		// brand's program.
		if _, err := tx.Programs.FindByBrand(ctx, brandID); err == nil {
			return nil, ErrVersionConflict
		} else if !errors.Is(err, repositories.ErrNotFound) {
			return nil, err
		}
	}
	return nil, errors.New("no free address for the loyalty program")
}

func (s *ProgramService) update(ctx context.Context, tx *repositories.Store, program *models.Program, in ProgramInput, now time.Time) error {
	before := *program
	in.apply(program)
	if before.Status != models.StatusDraft && program.Status == models.StatusDraft {
		return ErrBackToDraft
	}
	if err := saveChanged(ctx, tx, s.wallets, before, program, now); err != nil {
		return err
	}
	if program.StampsRequired == before.StampsRequired && program.Reward == before.Reward {
		return nil
	}
	return tx.Cards.RestartEmptyRounds(ctx, program.ID, program.StampsRequired, program.Reward)
}

// saveChanged stores a program that was changed from before, under its next
// version, and has the wallets told when its card looks different. When nothing
// is different it stores nothing.
func saveChanged(ctx context.Context, tx *repositories.Store, wallets WalletQueue, before models.Program, program *models.Program, now time.Time) error {
	if reflect.DeepEqual(before, *program) {
		return nil
	}
	redrawn := !sameCard(before, *program)
	if redrawn {
		program.DesignVersion++
	}
	program.Version++
	program.UpdatedAt = now
	err := tx.Programs.SaveIfVersion(ctx, program, before.Version)
	if errors.Is(err, repositories.ErrStale) {
		return ErrVersionConflict
	}
	if err != nil || !redrawn && before.Status != models.StatusDraft {
		return err
	}
	return wallets.programChanged(ctx, tx, program, now)
}

// sameCard reports whether a change of a program leaves its card as it was.
// Only the state and the time zone do not show on it.
func sameCard(before, after models.Program) bool {
	after.Status, after.Timezone = before.Status, before.Timezone
	return reflect.DeepEqual(before, after)
}

// clean trims the texts and writes the colors in lower case, so saving the
// same settings in another spelling is no change.
func (in *ProgramInput) clean() {
	for _, text := range []*string{
		&in.Name, &in.Reward,
		&in.Texts.StampsLabel, &in.Texts.RewardsLabel, &in.Texts.RewardMessage, &in.Texts.Terms, &in.Texts.Contact, &in.Texts.Operator,
	} {
		*text = strings.TrimSpace(*text)
	}
	if in.DisplayName != nil {
		name := strings.TrimSpace(*in.DisplayName)
		in.DisplayName = &name
	}
	for _, color := range []*string{
		&in.Style.Background, &in.Style.Text, &in.Style.Label, &in.Style.Stamp, &in.Style.Empty, &in.Style.Overlay, &in.Style.LogoBackground,
	} {
		*color = strings.ToLower(*color)
	}
	links := make([]models.Link, len(in.Texts.Links))
	for i, link := range in.Texts.Links {
		links[i] = models.Link{Label: strings.TrimSpace(link.Label), URL: strings.TrimSpace(link.URL)}
	}
	in.Texts.Links = links
}

// apply writes the settings onto the program.
func (in *ProgramInput) apply(program *models.Program) {
	program.Status = in.Status
	program.Name = in.Name
	program.DisplayName = in.DisplayName
	program.Reward = in.Reward
	program.StampsRequired = in.StampsRequired
	program.DailyLimit = in.DailyLimit
	program.Timezone = in.Timezone
	program.Locale = in.Locale
	program.Style = in.Style
	program.Texts = in.Texts
}

func programErr(err error) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return ErrProgramNotFound
	}
	return err
}
