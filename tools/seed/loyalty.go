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
func (s *seeder) ensureLoyalty(ctx context.Context, b brand, brandID string) error {
	if b.Loyalty == nil {
		return nil
	}
	path := "/brands/" + brandID
	editor := s.as(s.loyalty, b.Loyalty.By)
	var program struct {
		Slug    string `json:"slug"`
		JoinURL string `json:"join_url"`
	}
	// The loyalty service learns about the brand and its members from brand
	// events, so it answers 404 until they have arrived.
	created := false
	err := waitFor(ctx, eventWait, func() error {
		err := editor.json(ctx, http.MethodGet, path+"/program", nil, &program)
		if !hasCode(err, "program_not_found") {
			return err
		}
		created = true
		return editor.json(ctx, http.MethodPut, path+"/program", programBody(b), &program)
	})
	if err != nil {
		return fmt.Errorf("loyalty card: %w", err)
	}
	slog.Info("loyalty card ready", "brand", b.Name, "created", created, "customers get it at", program.JoinURL)
	if !created {
		return nil
	}
	for _, c := range b.Loyalty.Customers {
		if err := s.addCustomer(ctx, editor, path, program.Slug, c); err != nil {
			return fmt.Errorf("loyalty card of %s: %w", c.FirstName, err)
		}
	}
	return nil
}

// addCustomer takes a card the way a customer does, then stamps it and gives
// its rewards the way the counter does.
func (s *seeder) addCustomer(ctx context.Context, editor *client, brandPath, slug string, c customer) error {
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
		if err := editor.once().json(ctx, http.MethodPost, card+"/stamps", map[string]int{"count": stamps}, nil); err != nil {
			return err
		}
	}
	for range c.Used {
		if err := editor.once().json(ctx, http.MethodPost, card+"/claims", nil, nil); err != nil {
			return err
		}
	}
	return nil
}
