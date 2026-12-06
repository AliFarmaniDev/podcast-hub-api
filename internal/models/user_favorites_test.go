package models

import (
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

// TestFavoritePodcastsJoinTable checks the GORM favorites relation table name.
func TestFavoritePodcastsJoinTable(t *testing.T) {
	userSchema, err := schema.Parse(&User{}, &sync.Map{}, schema.NamingStrategy{})
	if err != nil {
		t.Fatalf("parse user schema: %v", err)
	}

	relation := userSchema.Relationships.Relations["FavoritePodcasts"]
	if relation == nil || relation.JoinTable == nil {
		t.Fatal("FavoritePodcasts must use a join table")
	}
	if relation.JoinTable.Table != "user_favorite_podcasts" {
		t.Fatalf("join table = %q, want %q", relation.JoinTable.Table, "user_favorite_podcasts")
	}
}
