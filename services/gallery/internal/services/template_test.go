package services

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/gallery/internal/models"
)

func TestNormalizeTag(t *testing.T) {
	tests := []struct {
		raw  string
		want string
		ok   bool
	}{
		{"Coffee", "coffee", true},
		{"  Warm   tones ", "warm tones", true},
		{"cold-brew_2026", "cold-brew_2026", true},
		{"Café", "café", true},
		{"", "", false},
		{"   ", "", false},
		{"-leading", "", false},
		{"no/slash", "", false},
		{"emoji ☕", "", false},
		{strings.Repeat("a", 40), strings.Repeat("a", 40), true},
		{strings.Repeat("a", 41), "", false},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, ok := NormalizeTag(tt.raw)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("NormalizeTag(%q) = %q, %v; want %q, %v", tt.raw, got, ok, tt.want, tt.ok)
			}
		})
	}
	if got := normalizeTags([]string{"Coffee", "autumn", "coffee", "bad/tag", " Autumn "}); !slices.Equal(got, []string{"autumn", "coffee"}) {
		t.Fatalf("normalizeTags = %v", got)
	}
}

func TestApplyUpdate(t *testing.T) {
	base := func() *models.Template {
		return &models.Template{
			Title: "Autumn post", Description: "Square", Category: "post", Tags: []string{"coffee"},
			Width: 1080, Height: 1080, Document: json.RawMessage(`{"a":1,"b":[1,2]}`),
		}
	}
	str := func(s string) *string { return &s }
	num := func(n int) *int { return &n }
	doc := func(s string) *json.RawMessage { r := json.RawMessage(s); return &r }
	tags := func(t ...string) *[]string { return &t }

	tests := []struct {
		name    string
		in      TemplateUpdate
		changed bool
	}{
		{"nothing", TemplateUpdate{}, false},
		{"same title with spaces", TemplateUpdate{Title: str(" Autumn post ")}, false},
		{"new title", TemplateUpdate{Title: str("Winter post")}, true},
		{"cleared description", TemplateUpdate{Description: str("")}, true},
		{"same category", TemplateUpdate{Category: str("post")}, false},
		{"new category", TemplateUpdate{Category: str("story")}, true},
		{"same tags in another spelling", TemplateUpdate{Tags: tags("Coffee", "coffee")}, false},
		{"new tags", TemplateUpdate{Tags: tags("coffee", "autumn")}, true},
		{"no tags", TemplateUpdate{Tags: tags()}, true},
		{"same content, other formatting", TemplateUpdate{Width: num(1080), Height: num(1080), Document: doc(`{ "b": [1, 2], "a": 1 }`)}, false},
		{"new document", TemplateUpdate{Width: num(1080), Height: num(1080), Document: doc(`{"a":2}`)}, true},
		{"new size", TemplateUpdate{Width: num(1080), Height: num(1920), Document: doc(`{"a":1,"b":[1,2]}`)}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tpl := base()
			changed, err := applyUpdate(tpl, tt.in)
			if err != nil || changed != tt.changed {
				t.Fatalf("changed = %v, %v; want %v", changed, err, tt.changed)
			}
		})
	}
}
