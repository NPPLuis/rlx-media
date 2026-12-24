package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
)

// programBody is the brand's loyalty card in its own colors, with a cup for the
// stamps.
func programBody(b brand) map[string]any {
	l := b.Loyalty
	dark, light := b.Colors[darkColor].Hex, b.Colors[lightColor].Hex
	return map[string]any{
		"status":          "active",
		"name":            l.Name,
		"reward":          l.Reward,
		"stamps_required": l.Stamps,
		"daily_limit":     nil,
		"timezone":        "Europe/Oslo",
		"locale":          "en",
		"style": map[string]any{
			"version": 1, "background": dark, "text": light, "label": light, "stamp": light, "empty": b.Colors[accentColor].Hex,
			"overlay": dark, "overlay_opacity": 40, "logo_background": dark, "backdrop": "color", "stamp_mark": "icon", "icon": "coffee",
			"shape": "circle", "empty_slot": "outline", "rows": "auto", "align": "center", "size": 100,
		},
		"texts": map[string]any{
			"version": 1, "stamps_label": "Stamps", "rewards_label": "Rewards", "reward_message": "You earned a reward",
			"terms": l.Terms, "contact": l.Contact, "operator": l.Operator, "links": []any{},
		},
	}
}

// ensureLoyalty makes the brand's loyalty card when it has none, with its
// customers. A card that is already there is left as it is, customers too.
// fresh tells that this run created the brand.
func (s *seeder) ensureLoyalty(ctx context.Context, b brand, brandID string, fresh bool) error {
	if b.Loyalty == nil {
		return nil
	}
	path := "/brands/" + brandID
	owner := s.as(s.loyalty, b.Owner)
	var program struct {
		Slug    string `json:"slug"`
		JoinURL string `json:"join_url"`
	}
	// The loyalty service learns about the brand from its events, so it answers
	// 404 until one has arrived. Kafka may no longer have those of a brand that
	// is older than the service, and then needs a new one. It makes the brand
	// known with its owner, which is why the owner does all of this.
	created, announced := false, fresh
	err := waitFor(ctx, eventWait, func() error {
		err := owner.json(ctx, http.MethodGet, path+"/program", nil, &program)
		if hasCode(err, "brand_not_found") && !announced {
			announced = true
			if err := s.announce(ctx, b, path); err != nil {
				return err
			}
		}
		if !hasCode(err, "program_not_found") {
			return err
		}
		created = true
		return owner.json(ctx, http.MethodPut, path+"/program", programBody(b), &program)
	})
	if err != nil {
		return fmt.Errorf("loyalty card: %w", err)
	}
	slog.Info("loyalty card ready", "brand", b.Name, "created", created, "customers get it at", program.JoinURL)
	if !created {
		return nil
	}
	for _, c := range b.Loyalty.Customers {
		if err := s.addCustomer(ctx, owner, path, program.Slug, c); err != nil {
			return fmt.Errorf("loyalty card of %s: %w", c.FirstName, err)
		}
	}
	return nil
}

// announce has the brands service send an event about a brand without changing
// anything in it: it uploads the logo again as it is. Saving the same texts
// would send none.
func (s *seeder) announce(ctx context.Context, b brand, path string) error {
	owner := s.as(s.brands, b.Owner)
	var logo []byte
	if err := owner.json(ctx, http.MethodGet, path+"/logo", nil, &logo); err != nil {
		return fmt.Errorf("read the logo: %w", err)
	}
	return owner.upload(ctx, http.MethodPut, path+"/logo", "logo", logo, nil)
}

// addCustomer takes a card the way a customer does, then stamps it and gives
// its rewards the way the counter does.
func (s *seeder) addCustomer(ctx context.Context, owner *client, brandPath, slug string, c customer) error {
	var joined struct {
		Card struct {
			Code string `json:"code"`
		} `json:"card"`
	}
	body := map[string]any{"first_name": c.FirstName, "accepted_terms": true}
	if err := s.loyalty.json(ctx, http.MethodPost, "/public/programs/"+url.PathEscape(slug)+"/cards", body, &joined); err != nil {
		return err
	}
	card := brandPath + "/cards/" + joined.Card.Code
	for _, stamps := range c.Visits {
		if err := owner.once().json(ctx, http.MethodPost, card+"/stamps", map[string]int{"count": stamps}, nil); err != nil {
			return err
		}
	}
	for range c.Used {
		if err := owner.once().json(ctx, http.MethodPost, card+"/claims", nil, nil); err != nil {
			return err
		}
	}
	return nil
}
