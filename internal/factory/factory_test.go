package factory

import (
	"testing"

	"podcast/internal/models"
)

// TestNewUserRolesAndIdentity checks seed roles and generated email addresses.
func TestNewUserRolesAndIdentity(t *testing.T) {
	tests := []struct {
		index int
		role  string
		email string
	}{
		{index: 1, role: models.RoleAdmin, email: "seed-admin-01@example.test"},
		{index: AdminCount, role: models.RoleAdmin, email: "seed-admin-05@example.test"},
		{index: AdminCount + 1, role: models.RoleUser, email: "seed-user-06@example.test"},
		{index: UserCount, role: models.RoleUser, email: "seed-user-30@example.test"},
	}

	for _, tt := range tests {
		user := NewUser(tt.index, "password-hash")
		if user.Role != tt.role || user.Email != tt.email {
			t.Errorf("NewUser(%d) = role %q, email %q; want %q, %q", tt.index, user.Role, user.Email, tt.role, tt.email)
		}
	}
}

// TestNewPodcastUsesRelatedIDs checks that factory relations are preserved.
func TestNewPodcastUsesRelatedIDs(t *testing.T) {
	podcast := NewPodcast(1, 7, 12)
	if podcast.UserID != 7 || podcast.CategoryID != 12 {
		t.Fatalf("got user/category IDs %d/%d, want 7/12", podcast.UserID, podcast.CategoryID)
	}
}
