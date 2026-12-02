package handlers

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// validate decodes body into dst and runs the binding rules, returning the
// field errors as the API reports them.
func validate(t *testing.T, body string, dst any) map[string]string {
	t.Helper()
	if err := json.Unmarshal([]byte(body), dst); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	err := binding.Validator.ValidateStruct(dst)
	if err == nil {
		return nil
	}
	var invalid validator.ValidationErrors
	if !errors.As(err, &invalid) {
		t.Fatalf("unexpected error: %v", err)
	}
	return fieldErrors(invalid)
}

func assertFields(t *testing.T, got, want map[string]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("fields[%q] = %q, want %q (all: %v)", k, got[k], v, got)
		}
	}
}

const (
	designID   = `"design_id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77"`
	minimalDoc = `"width":1080,"height":1080,"document":{"nodes":[]}`
	badTag     = "must be 1 to 40 letters, digits, spaces, hyphens or underscores, starting with a letter or digit"
	categories = "must be one of post, story, banner, presentation, print, other"
)

func TestPublishTemplateValidation(t *testing.T) {
	base := designID + `,"title":"Autumn post","category":"post",` + minimalDoc
	elevenTags := `["a","b","c","d","e","f","g","h","i","j","k"]`
	big := `{"x":"` + strings.Repeat("a", maxDocumentBytes) + `"}`
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"minimal", `{` + base + `}`, nil},
		{"with description and tags", `{` + base + `,"description":"Square","tags":["coffee","Warm tones"]}`, nil},
		{"missing everything", `{}`, map[string]string{
			"design_id": "is required", "title": "is required", "category": "is required",
			"width": "is required", "height": "is required", "document": "is required",
		}},
		{"bad design ID", `{"design_id":"42","title":"Post","category":"post",` + minimalDoc + `}`, map[string]string{"design_id": "must be an ID"}},
		{"blank title", `{` + designID + `,"title":"  ","category":"post",` + minimalDoc + `}`, map[string]string{"title": "must not be blank"}},
		{"long title", `{` + designID + `,"title":"` + strings.Repeat("a", 101) + `","category":"post",` + minimalDoc + `}`, map[string]string{"title": "must be at most 100 characters"}},
		{"long description", `{` + base + `,"description":"` + strings.Repeat("a", 1001) + `"}`, map[string]string{"description": "must be at most 1000 characters"}},
		{"unknown category", `{` + designID + `,"title":"Post","category":"meme",` + minimalDoc + `}`, map[string]string{"category": categories}},
		{"bad tag", `{` + base + `,"tags":["ok","no/slash"]}`, map[string]string{"tags[1]": badTag}},
		{"too many tags", `{` + base + `,"tags":` + elevenTags + `}`, map[string]string{"tags": "must have at most 10 entries"}},
		{"zero width", `{` + designID + `,"title":"Post","category":"post","width":0,"height":10,"document":{}}`, map[string]string{"width": "is required"}},
		{"too tall", `{` + designID + `,"title":"Post","category":"post","width":10,"height":10001,"document":{}}`, map[string]string{"height": "must be at most 10000"}},
		{"array document", `{` + designID + `,"title":"Post","category":"post","width":10,"height":10,"document":[]}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
		{"document too large", `{` + designID + `,"title":"Post","category":"post","width":10,"height":10,"document":` + big + `}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &publishTemplateRequest{}), tt.want)
		})
	}
}

func TestUpdateTemplateValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"nothing", `{}`, nil},
		{"title and tags", `{"title":"Winter post","tags":[]}`, nil},
		{"empty description", `{"description":""}`, nil},
		{"new content", `{` + minimalDoc + `}`, nil},
		{"blank title", `{"title":" "}`, map[string]string{"title": "must not be blank"}},
		{"unknown category", `{"category":"meme"}`, map[string]string{"category": categories}},
		{"bad tag", `{"tags":["-x"]}`, map[string]string{"tags[0]": badTag}},
		{"document without size", `{"document":{}}`, map[string]string{"document": "width, height and document must be sent together"}},
		{"size without document", `{"width":10,"height":10}`, map[string]string{"document": "width, height and document must be sent together"}},
		{"bad width", `{"width":0,"height":10,"document":{}}`, map[string]string{"width": "must be at least 1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &updateTemplateRequest{}), tt.want)
		})
	}
}
