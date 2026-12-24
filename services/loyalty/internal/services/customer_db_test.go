package services

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/in-th3-l00p/rlxmedia/services/loyalty/internal/models"
)

func TestJoin(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana := caller()
	brand := f.brand(t, "Northwind Coffee", ana, nil)
	p := f.program(t, ana, brand, func(in *ProgramInput) { in.Status = models.StatusDraft })
	ip := netip.MustParseAddr("203.0.113.7")

	// Nobody outside the brand can tell a draft from nothing.
	_, err := f.cards.PublicProgram(ctx, p.Slug)
	wantErr(t, err, ErrProgramNotFound)
	_, _, err = f.cards.Join(ctx, p.Slug, "Maria", ip)
	wantErr(t, err, ErrProgramNotFound)
	_, err = f.cards.PublicProgram(ctx, "no-such-program")
	wantErr(t, err, ErrProgramNotFound)

	f.change(t, ana, brand, func(*ProgramInput) {})
	public, err := f.cards.PublicProgram(ctx, p.Slug)
	if err != nil || public.BrandName != "Northwind Coffee" || public.Program.Reward != "Free coffee" {
		t.Fatalf("public program = %+v, %v", public, err)
	}

	c, token, err := f.cards.Join(ctx, p.Slug, "  Ana   Maria ", ip)
	if err != nil {
		t.Fatal(err)
	}
	if c.Card.FirstName != "Ana Maria" || c.Card.Stamps != 0 || c.Card.RoundStampsRequired != 8 || c.Card.RoundReward != "Free coffee" ||
		c.Card.BrandID != brand || c.Program.BrandName != "Northwind Coffee" {
		t.Fatalf("card = %+v", c)
	}
	if code, ok := parseCode(c.Card.Code); !ok || code != c.Card.Code {
		t.Fatalf("code = %q", c.Card.Code)
	}
	f.stamp(t, ana, &c.Card, 9)
	mine, err := f.cards.CustomerCard(ctx, token)
	if err != nil || mine.Card.ID != c.Card.ID || mine.Card.Stamps != 1 || len(mine.Rewards) != 1 {
		t.Fatalf("customer card = %+v, %v", mine, err)
	}

	// The name chosen for the card wins over the brand's own.
	f.change(t, ana, brand, func(in *ProgramInput) { in.DisplayName = &[]string{"Northwind"}[0] })
	if public, err := f.cards.PublicProgram(ctx, p.Slug); err != nil || public.BrandName != "Northwind" {
		t.Fatalf("public program = %+v, %v", public, err)
	}

	// A paused program makes no new cards but still opens the old ones.
	f.change(t, ana, brand, func(in *ProgramInput) { in.Status = models.StatusPaused })
	if public, err := f.cards.PublicProgram(ctx, p.Slug); err != nil || public.Program.Status != models.StatusPaused {
		t.Fatalf("paused program = %+v, %v", public, err)
	}
	_, _, err = f.cards.Join(ctx, p.Slug, "Maria", ip)
	wantErr(t, err, ErrProgramNotActive)
	if _, err := f.cards.CustomerCard(ctx, token); err != nil {
		t.Fatal(err)
	}
}

func TestNewCardsAreLimited(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	_, p := f.shop(t, nil)
	_, q := f.shop(t, nil)
	ip := netip.MustParseAddr("203.0.113.7")
	join := func(p *models.Program, ip netip.Addr) error {
		_, _, err := f.cards.Join(ctx, p.Slug, "Maria", ip)
		return err
	}
	for i := range maxNewCards {
		if err := join(p, ip); err != nil {
			t.Fatalf("card %d: %v", i+1, err)
		}
	}
	wantErr(t, join(p, ip), ErrTooManyCards)
	if n := f.count(t, &models.Card{}, "program_id = ?", p.ID); n != maxNewCards {
		t.Fatalf("%d cards", n)
	}
	// Another connection and another program have limits of their own.
	if err := join(p, netip.MustParseAddr("203.0.113.8")); err != nil {
		t.Fatal(err)
	}
	if err := join(q, ip); err != nil {
		t.Fatal(err)
	}
	f.clock.advance(newCardsPeriod)
	if err := join(p, ip); err != nil {
		t.Fatalf("an hour later: %v", err)
	}
}

func TestDeleteCustomerCard(t *testing.T) {
	f := newFixture(t)
	ctx := context.Background()
	ana, p := f.shop(t, nil)
	card, token := f.join(t, p, "Maria")
	other, otherToken := f.join(t, p, "Ioana")
	f.stamp(t, ana, card, 1)

	forged := NewCardTokens("another-secret-0123456789abcdef01234567").View(card.ID)
	wantErr(t, f.cards.DeleteCustomerCard(ctx, forged), ErrCardNotFound)
	_, err := f.cards.CustomerCard(ctx, forged)
	wantErr(t, err, ErrCardNotFound)

	f.clock.advance(time.Hour)
	if err := f.cards.DeleteCustomerCard(ctx, token); err != nil {
		t.Fatal(err)
	}
	row := f.row(t, card.ID)
	if row.FirstName != "" || row.DeletedAt == nil || !row.DeletedAt.Equal(f.clock.now()) || row.Revision != 3 {
		t.Fatalf("row = %+v", row)
	}
	_, err = f.cards.CustomerCard(ctx, token)
	wantErr(t, err, ErrCardNotFound)
	wantErr(t, f.cards.DeleteCustomerCard(ctx, token), ErrCardNotFound)
	_, err = f.cards.Stamp(ctx, ana, p.BrandID, card.Code, uuid.New(), 1)
	wantErr(t, err, ErrCardNotFound)
	if _, err := f.cards.CustomerCard(ctx, otherToken); err != nil || f.row(t, other.ID).FirstName != "Ioana" {
		t.Fatalf("the other customer's card: %v", err)
	}
}
