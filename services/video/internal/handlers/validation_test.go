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

func TestCreateProjectValidation(t *testing.T) {
	big := `{"x":"` + strings.Repeat("a", maxDocumentBytes) + `"}`
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"minimal", `{"name":"Autumn roast","width":1920,"height":1080}`, nil},
		{"with fps and document", `{"name":"Autumn roast","width":1080,"height":1920,"fps":25,"document":{"tracks":[]}}`, nil},
		{"blank name", `{"name":"  ","width":1920,"height":1080}`, map[string]string{"name": "must not be blank"}},
		{"missing size", `{"name":"Reel"}`, map[string]string{"width": "is required", "height": "is required"}},
		{"too wide", `{"name":"Reel","width":4098,"height":1080}`, map[string]string{"width": "must be at most 4096"}},
		{"too small", `{"name":"Reel","width":8,"height":1080}`, map[string]string{"width": "must be at least 16"}},
		{"odd height", `{"name":"Reel","width":1920,"height":1081}`, map[string]string{"height": "must be an even number"}},
		{"unknown frame rate", `{"name":"Reel","width":1920,"height":1080,"fps":29}`, map[string]string{"fps": "must be one of 24, 25, 30, 50, 60"}},
		{"array document", `{"name":"Reel","width":1920,"height":1080,"document":[]}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
		{"document too large", `{"name":"Reel","width":1920,"height":1080,"document":` + big + `}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &createProjectRequest{}), tt.want)
		})
	}
}

func TestUpdateProjectValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"version only", `{"version":3}`, nil},
		{"document", `{"version":1,"document":{"tracks":[]}}`, nil},
		{"frame rate", `{"version":1,"fps":60}`, nil},
		{"missing version", `{"name":"Reel"}`, map[string]string{"version": "is required"}},
		{"blank name", `{"version":1,"name":""}`, map[string]string{"name": "must not be blank"}},
		{"odd width", `{"version":1,"width":1279}`, map[string]string{"width": "must be an even number"}},
		{"zero fps", `{"version":1,"fps":0}`, map[string]string{"fps": "must be one of 24, 25, 30, 50, 60"}},
		{"array document", `{"version":1,"document":[1]}`, map[string]string{"document": "must be a JSON object, at most 2 MiB"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &updateProjectRequest{}), tt.want)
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
