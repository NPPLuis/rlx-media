package handlers

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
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

func TestCreateBrandValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"name only", `{"name": "Northwind"}`, nil},
		{"with colors", `{"name": "Northwind", "colors": [{"name": "Ink", "hex": "#1A2b3c"}]}`, nil},
		{"blank name", `{"name": "   "}`, map[string]string{"name": "must not be blank"}},
		{"missing name", `{}`, map[string]string{"name": "is required"}},
		{"long name", `{"name": "` + strings.Repeat("a", 101) + `"}`, map[string]string{"name": "must be at most 100 characters"}},
		{"short hex", `{"name": "N", "colors": [{"name": "Ink", "hex": "#abc"}]}`, map[string]string{"colors[0].hex": "must be a hex color such as #1a2b3c"}},
		{"hex without hash", `{"name": "N", "colors": [{"name": "Ink", "hex": "1a2b3c"}]}`, map[string]string{"colors[0].hex": "must be a hex color such as #1a2b3c"}},
		{"blank color name", `{"name": "N", "colors": [{"name": "Ink", "hex": "#000000"}, {"name": " ", "hex": "#ffffff"}]}`, map[string]string{"colors[1].name": "must not be blank"}},
		{"too many colors", `{"name": "N", "colors": [` + strings.TrimSuffix(strings.Repeat(`{"name": "c", "hex": "#000000"},`, 13), ",") + `]}`, map[string]string{"colors": "must have at most 12 items"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validate(t, tt.body, &createBrandRequest{})
			assertFields(t, got, tt.want)
		})
	}
}

func TestUpdateBrandValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"empty patch", `{}`, nil},
		{"block array", `{"description": [{"type": "paragraph", "content": []}]}`, nil},
		{"empty array", `{"description": []}`, nil},
		{"object is not a document", `{"description": {"type": "paragraph"}}`, map[string]string{"description": "must be a JSON array of blocks, at most 512 KiB"}},
		{"string is not a document", `{"description": "hello"}`, map[string]string{"description": "must be a JSON array of blocks, at most 512 KiB"}},
		{"too large", `{"description": ["` + strings.Repeat("x", maxDescriptionBytes) + `"]}`, map[string]string{"description": "must be a JSON array of blocks, at most 512 KiB"}},
		{"blank name", `{"name": ""}`, map[string]string{"name": "must not be blank"}},
		{"clear colors", `{"colors": []}`, nil},
		{"short description", `{"short_description": "Coffee roasted in small batches in Oslo"}`, nil},
		{"clear short description", `{"short_description": ""}`, nil},
		{"short description too long", `{"short_description": "` + strings.Repeat("é", 281) + `"}`, map[string]string{"short_description": "must be at most 280 characters"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validate(t, tt.body, &updateBrandRequest{})
			assertFields(t, got, tt.want)
		})
	}
}

const fontFile = "01a23aa5-8aa7-7774-ae30-89e07e4506fc"

func TestUpdateBrandFontsValidation(t *testing.T) {
	font := func(name, weight string) string {
		return `{"name": "` + name + `", "weight": ` + weight + `, "resource_id": "` + fontFile + `"}`
	}
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"no fonts", `{"fonts": []}`, nil},
		{"a static font", `{"fonts": [` + font("Inter", "400") + `]}`, nil},
		{"a variable font", `{"fonts": [` + font("Inter", "0") + `]}`, nil},
		{"blank name", `{"fonts": [` + font(" ", "400") + `]}`, map[string]string{"fonts[0].name": "must not be blank"}},
		{"long name", `{"fonts": [` + font(strings.Repeat("a", 61), "400") + `]}`, map[string]string{"fonts[0].name": "must be at most 60 characters"}},
		{"odd weight", `{"fonts": [` + font("Inter", "450") + `]}`, map[string]string{"fonts[0].weight": "must be one of: 0, 100, 200, 300, 400, 500, 600, 700, 800, 900"}},
		{"missing weight", `{"fonts": [{"name": "Inter", "resource_id": "` + fontFile + `"}]}`, map[string]string{"fonts[0].weight": "is required"}},
		{"missing file", `{"fonts": [{"name": "Inter", "weight": 400}]}`, map[string]string{"fonts[0].resource_id": "is required"}},
		{"too many fonts", `{"fonts": [` + strings.TrimSuffix(strings.Repeat(font("Inter", "400")+",", 25), ",") + `]}`, map[string]string{"fonts": "must have at most 24 items"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validate(t, tt.body, &updateBrandRequest{})
			assertFields(t, got, tt.want)
		})
	}
}

func TestFontConflicts(t *testing.T) {
	file := func(n byte) uuid.UUID { return uuid.UUID{15: n} }
	weight := func(w int) *int { return &w }
	tests := []struct {
		name  string
		fonts []fontInput
		want  map[string]string
	}{
		{"one family, two weights", []fontInput{{"Inter", weight(400), file(1)}, {"Inter", weight(700), file(2)}}, nil},
		{"two families, same weight", []fontInput{{"Inter", weight(400), file(1)}, {"Lora", weight(400), file(2)}}, nil},
		{"same weight twice, names differ in case", []fontInput{{"Inter", weight(400), file(1)}, {" inter", weight(400), file(2)}},
			map[string]string{"fonts[1].weight": "another file of this font has this weight"}},
		{"one file twice", []fontInput{{"Inter", weight(400), file(1)}, {"Lora", weight(700), file(1)}},
			map[string]string{"fonts[1].resource_id": "is already used by another font"}},
		{"variable after static", []fontInput{{"Inter", weight(400), file(1)}, {"Inter", weight(0), file(2)}},
			map[string]string{"fonts[1].weight": "a variable font is the only file of its family"}},
		{"static after variable", []fontInput{{"Inter", weight(0), file(1)}, {"Inter", weight(700), file(2)}},
			map[string]string{"fonts[1].weight": "a variable font is the only file of its family"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fontConflicts(tt.fonts)
			if len(got) == 0 {
				got = nil
			}
			assertFields(t, got, tt.want)
		})
	}
}

func TestCollaboratorValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"editor", `{"email": "ana@example.com", "role": "editor"}`, nil},
		{"owner cannot be granted", `{"email": "ana@example.com", "role": "owner"}`, map[string]string{"role": "must be one of: editor, viewer"}},
		{"bad email", `{"email": "ana", "role": "viewer"}`, map[string]string{"email": "must be a valid email address"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validate(t, tt.body, &addCollaboratorRequest{})
			assertFields(t, got, tt.want)
		})
	}
}

func TestAttachment(t *testing.T) {
	got := attachment(`brief "final" é's.pdf`)
	want := `attachment; filename="brief _final_ _'s.pdf"; filename*=UTF-8''brief%20%22final%22%20%C3%A9%27s.pdf`
	if got != want {
		t.Fatalf("attachment = %s\nwant          %s", got, want)
	}
}

func assertFields(t *testing.T, got, want map[string]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Fatalf("fields = %v, want %v", got, want)
		}
	}
}
