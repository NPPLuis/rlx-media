package handlers

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
)

const (
	folderNameMsg = "must be 1 to 100 characters without slashes or control characters"
	fileNameMsg   = "must be 1 to 255 bytes without slashes or control characters"
	tagMsg        = "must be 1 to 40 letters, digits, spaces, hyphens or underscores, starting with a letter or digit"
)

func TestFolderValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"name only", `{"name": "Campaigns"}`, nil},
		{"inside a folder", `{"name": "Spring", "parent_id": "0193a4c2-5b1e-7c3d-8e4f-5a6b7c8d9e0f"}`, nil},
		{"missing name", `{}`, map[string]string{"name": "is required"}},
		{"blank name", `{"name": "  "}`, map[string]string{"name": "must not be blank"}},
		{"slash", `{"name": "a/b"}`, map[string]string{"name": folderNameMsg}},
		{"too long", `{"name": "` + strings.Repeat("a", 101) + `"}`, map[string]string{"name": folderNameMsg}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &createFolderRequest{}), tt.want)
		})
	}
}

func TestUpdateFolderValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"empty patch", `{}`, nil},
		{"move to the top", `{"parent_id": null}`, nil},
		{"rename", `{"name": "Archive"}`, nil},
		{"dot dot", `{"name": ".."}`, map[string]string{"name": folderNameMsg}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &updateFolderRequest{}), tt.want)
		})
	}
}

func TestUpdateResourceValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"empty patch", `{}`, nil},
		{"rename", `{"name": "Brand guide 2027.pdf"}`, nil},
		{"path", `{"name": "../guide.pdf"}`, map[string]string{"name": fileNameMsg}},
		{"empty", `{"name": ""}`, map[string]string{"name": fileNameMsg}},
		{"too long", `{"name": "` + strings.Repeat("a", 256) + `"}`, map[string]string{"name": fileNameMsg}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &updateResourceRequest{}), tt.want)
		})
	}
}

func TestTagValidation(t *testing.T) {
	tests := []struct {
		name string
		body string
		want map[string]string
	}{
		{"word", `{"name": "Logo"}`, nil},
		{"words", `{"name": "social media"}`, nil},
		{"missing", `{}`, map[string]string{"name": "is required"}},
		{"punctuation", `{"name": "logo!"}`, map[string]string{"name": tagMsg}},
		{"too long", `{"name": "` + strings.Repeat("a", 41) + `"}`, map[string]string{"name": tagMsg}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFields(t, validate(t, tt.body, &addTagRequest{}), tt.want)
		})
	}
}

func TestNullableID(t *testing.T) {
	id := uuid.MustParse("0193a4c2-5b1e-7c3d-8e4f-5a6b7c8d9e0f")
	tests := []struct {
		name    string
		body    string
		set     bool
		id      *uuid.UUID
		invalid bool
	}{
		{"absent", `{}`, false, nil, false},
		{"null", `{"folder_id": null}`, true, nil, false},
		{"id", `{"folder_id": "` + id.String() + `"}`, true, &id, false},
		{"not an id", `{"folder_id": "abc"}`, true, nil, true},
		{"number", `{"folder_id": 4}`, true, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req updateResourceRequest
			if err := json.Unmarshal([]byte(tt.body), &req); err != nil {
				t.Fatal(err)
			}
			got := req.FolderID
			if got.Set != tt.set || got.Invalid != tt.invalid || (got.ID == nil) != (tt.id == nil) || (got.ID != nil && *got.ID != *tt.id) {
				t.Fatalf("parsed %+v", got)
			}
			move := got.update()
			switch {
			case !tt.set && move != nil:
				t.Fatal("an absent field moved the file")
			case tt.set && !tt.invalid && tt.id == nil && (move == nil || move.Valid):
				t.Fatal("null did not move the file to the top")
			case tt.id != nil && (move == nil || !move.Valid || move.UUID != *tt.id):
				t.Fatalf("move = %+v", move)
			}
		})
	}
}
