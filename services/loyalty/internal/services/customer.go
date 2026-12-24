package services

import (
	"context"
	"errors"
	"net/netip"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/repositories"
)

// codeAttempts is how many codes are tried for a new card. With 32^8 codes
// a taken one is rare.
const codeAttempts = 5

// PublicProgram is a program as customers see it.
type PublicProgram struct {
	Program models.Program
	// BrandName is the brand's name on the card.
	BrandName string
}

// CustomerCard is a card as its customer sees it.
type CustomerCard struct {
	Card models.Card
	// Rewards are the ones earned and not used yet, the oldest first.
	Rewards []models.CardReward
	Program PublicProgram
}

// PublicProgram returns what a customer sees before they ask for a card.
// Anyone may. A draft is not found.
func (s *CardService) PublicProgram(ctx context.Context, slug string) (*PublicProgram, error) {
	program, err := s.store.Programs.FindBySlug(ctx, slug)
	if err != nil {
		return nil, programErr(err)
	}
	return publicProgram(ctx, s.store, program)
}

// Join makes a card for a new customer and returns it with the token that
// opens its page. Anyone may; ip is the address the customer comes from.
func (s *CardService) Join(ctx context.Context, slug, firstName string, ip netip.Addr) (*CustomerCard, string, error) {
	var result *CustomerCard
	err := s.store.Transaction(ctx, func(tx *repositories.Store) error {
		// Locked against being saved, so the card gets the rules that hold
		// when it is stored.
		program, err := tx.Programs.FindBySlugForShare(ctx, slug)
		if err != nil {
			return programErr(err)
		}
		public, err := publicProgram(ctx, tx, program)
		if err != nil {
			return err
		}
		if program.Status != models.StatusActive {
			return ErrProgramNotActive
		}
		now := s.now()
		if !s.newCards.hit(program.ID.String()+" "+connectionKey(ip), now) {
			return ErrTooManyCards
		}
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		card := &models.Card{
			ID:        id,
			ProgramID: program.ID,
			BrandID:   program.BrandID,
			FirstName: cleanName(firstName),
			Revision:  1,
			CreatedAt: now,
			UpdatedAt: now,
		}
		startRound(card, program)
		if err := createCard(ctx, tx, card); err != nil {
			return err
		}
		result = &CustomerCard{Card: *card, Program: *public}
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	return result, s.tokens.View(result.Card.ID), nil
}

// createCard stores the card under a free code.
func createCard(ctx context.Context, tx *repositories.Store, card *models.Card) error {
	for range codeAttempts {
		card.Code = newCode()
		if err := tx.Cards.Create(ctx, card); !errors.Is(err, repositories.ErrDuplicate) {
			return err
		}
	}
	return errors.New("no free code for the card")
}

// CustomerCard returns the card a token opens, whatever state its program is
// in.
func (s *CardService) CustomerCard(ctx context.Context, token string) (*CustomerCard, error) {
	id, err := s.tokens.ParseView(token)
	if err != nil {
		return nil, err
	}
	card, err := s.store.Cards.Find(ctx, id)
	if err != nil {
		return nil, cardErr(err)
	}
	program, err := s.store.Programs.FindByBrand(ctx, card.BrandID)
	if err != nil {
		return nil, cardErr(err)
	}
	name, err := brandName(ctx, s.store, program)
	if err != nil {
		return nil, err
	}
	rewards, err := s.store.Rewards.Unused(ctx, card.ID)
	if err != nil {
		return nil, err
	}
	return &CustomerCard{Card: *card, Rewards: rewards, Program: PublicProgram{Program: *program, BrandName: name}}, nil
}

// DeleteCustomerCard deletes the card a token opens, at its customer's wish.
func (s *CardService) DeleteCustomerCard(ctx context.Context, token string) error {
	id, err := s.tokens.ParseView(token)
	if err != nil {
		return err
	}
	return s.store.Transaction(ctx, func(tx *repositories.Store) error { return s.delete(ctx, tx, id) })
}

func publicProgram(ctx context.Context, store *repositories.Store, program *models.Program) (*PublicProgram, error) {
	if program.Status == models.StatusDraft {
		return nil, ErrProgramNotFound
	}
	name, err := brandName(ctx, store, program)
	if err != nil {
		return nil, err
	}
	return &PublicProgram{Program: *program, BrandName: name}, nil
}

// brandName is the brand's name on the card: the one chosen for the card, or
// else the one the brand has.
func brandName(ctx context.Context, store *repositories.Store, program *models.Program) (string, error) {
	if program.DisplayName != nil {
		return *program.DisplayName, nil
	}
	brand, err := store.Brands.Find(ctx, program.BrandID)
	if err != nil {
		return "", programErr(err)
	}
	return brand.Name, nil
}
