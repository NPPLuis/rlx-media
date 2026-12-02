package services

import (
	"errors"
	"testing"

	"github.com/in-th3-l00p/rlxmedia/services/brands/internal/models"
)

func TestAuthorize(t *testing.T) {
	tests := []struct {
		name       string
		memberRole string
		admin      bool
		need       string
		wantRole   string
		wantErr    error
	}{
		{"outsider cannot see the brand", "", false, models.RoleViewer, "", ErrBrandNotFound},
		{"viewer reads", models.RoleViewer, false, models.RoleViewer, models.RoleViewer, nil},
		{"viewer cannot edit", models.RoleViewer, false, models.RoleEditor, "", ErrForbidden},
		{"viewer cannot manage", models.RoleViewer, false, models.RoleOwner, "", ErrForbidden},
		{"editor edits", models.RoleEditor, false, models.RoleEditor, models.RoleEditor, nil},
		{"editor cannot manage", models.RoleEditor, false, models.RoleOwner, "", ErrForbidden},
		{"owner manages", models.RoleOwner, false, models.RoleOwner, models.RoleOwner, nil},
		{"admin outside the brand acts as owner", "", true, models.RoleOwner, models.RoleOwner, nil},
		{"admin who is a viewer acts as owner", models.RoleViewer, true, models.RoleOwner, models.RoleOwner, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			role, err := authorize(tt.memberRole, tt.admin, tt.need)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if role != tt.wantRole {
				t.Fatalf("role = %q, want %q", role, tt.wantRole)
			}
		})
	}
}
