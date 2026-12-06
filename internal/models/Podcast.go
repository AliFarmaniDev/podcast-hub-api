package models

import "gorm.io/gorm"

// Podcast stores an episode entry and its owner and category relations.
type Podcast struct {
	gorm.Model
	Title         string   `gorm:"size:200;not null" json:"title"`
	Description   string   `gorm:"type:text" json:"description"`
	CoverImageURL string   `gorm:"size:2048" json:"cover_image_url"`
	UserID        uint     `gorm:"not null;index" json:"user_id"`
	CategoryID    uint     `gorm:"not null;index" json:"category_id"`
	User          User     `json:"user,omitempty"`
	Category      Category `json:"category,omitempty"`
	Guests        []Guest  `gorm:"many2many:podcast_guests" json:"guests,omitempty"`
}
