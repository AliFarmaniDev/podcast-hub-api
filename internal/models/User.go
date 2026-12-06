package models

import "gorm.io/gorm"

// User roles control access to protected API routes.
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

// User stores account details and podcast relationships.
type User struct {
	gorm.Model
	Name             string    `gorm:"size:100;not null" json:"name"`
	Email            string    `gorm:"size:255;not null;uniqueIndex" json:"email"`
	PasswordHash     string    `gorm:"not null" json:"-"` // Never expose password hashes in API responses.
	Role             string    `gorm:"size:20;not null;default:user" json:"role"`
	Podcasts         []Podcast `gorm:"foreignKey:UserID" json:"podcasts,omitempty"`
	FavoritePodcasts []Podcast `gorm:"many2many:user_favorite_podcasts" json:"favorite_podcasts,omitempty"` // GORM stores favorites in a join table.
}
