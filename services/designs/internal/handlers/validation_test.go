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

func TestCreateDesignValidation(t *testing.T) {
	big := `{"x":"` + strings.Repeat("a", maxDocumentBytes) + `"}`
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"minimal", `{"name":"Autumn post","width":1080,"height":1080}`, nil},
		{"with document", `{"name":"Autumn post","width":1080,"height":1080,"document":{"nodes":[]}}`, nil},
		{"from a template", `{"name":"Autumn post","width":1080,"height":1080,"template_id":"01a22700-3c1e-7b45-9d0a-6f2e8c1b4a77"}`, nil},
		{"blank name", `{"name":"  ","width":1080,"height":1080}`, map[string]string{"name": "must not be blank"}},
		{"missing size", `{"name":"Post"}`, map[string]string{"width": "is required", "height": "is required"}},
		{"too wide", `{"name":"Post","width":10001,"height":1}`, map[string]string{"width": "must be at most 10000"}},
		{"negative height", `{"name":"Post","width":10,"height":-5}`, map[string]string{"height": "must be at least 1"}},
		{"array document", `{"name":"Post","width":10,"height":10,"document":[]}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
		{"string document", `{"name":"Post","width":10,"height":10,"document":"x"}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
		{"document too large", `{"name":"Post","width":10,"height":10,"document":` + big + `}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &createDesignRequest{}), tt.want)
		})
	}
}

func TestUpdateDesignValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"version only", `{"version":3}`, nil},
		{"document", `{"version":1,"document":{"background":"#ffffff","nodes":[]}}`, nil},
		{"missing version", `{"name":"Post"}`, map[string]string{"version": "is required"}},
		{"blank name", `{"version":1,"name":""}`, map[string]string{"name": "must not be blank"}},
		{"zero width", `{"version":1,"width":0}`, map[string]string{"width": "must be at least 1"}},
		{"array document", `{"version":1,"document":[1]}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &updateDesignRequest{}), tt.want)
		})
	}
}

func TestRestoreValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"ok", `{"version":4}`, nil},
		{"missing version", `{}`, map[string]string{"version": "is required"}},
		{"zero version", `{"version":0}`, map[string]string{"version": "is required"}},
		{"negative version", `{"version":-2}`, map[string]string{"version": "must be at least 1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &restoreRequest{}), tt.want)
		})
	}
}
