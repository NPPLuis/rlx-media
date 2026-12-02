package services

import (
	"errors"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/video/internal/models"
)

func TestAuthorize(t *testing.T) {
	tests := []struct {
		name       string
		memberRole string
		admin      bool
		known      bool
		need       string
		wantRole   string
		wantErr    error
	}{
		{"outsider cannot see the project", "", false, true, models.RoleViewer, "", ErrProjectNotFound},
		{"viewer reads", models.RoleViewer, false, true, models.RoleViewer, models.RoleViewer, nil},
		{"viewer cannot edit", models.RoleViewer, false, true, models.RoleEditor, "", ErrForbidden},
		{"editor edits", models.RoleEditor, false, true, models.RoleEditor, models.RoleEditor, nil},
		{"owner edits", models.RoleOwner, false, true, models.RoleEditor, models.RoleOwner, nil},
		{"admin outside a brand acts as owner", "", true, true, models.RoleEditor, models.RoleOwner, nil},
		{"admin who is a viewer acts as owner", models.RoleViewer, true, true, models.RoleEditor, models.RoleOwner, nil},
		{"admin cannot use a brand that does not exist", "", true, false, models.RoleEditor, "", ErrProjectNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			role, err := authorize(tt.memberRole, tt.admin, tt.known, tt.need, ErrProjectNotFound)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if role != tt.wantRole {
				t.Fatalf("role = %q, want %q", role, tt.wantRole)
			}
		})
	}
}
