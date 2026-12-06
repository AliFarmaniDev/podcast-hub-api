package models

import "gorm.io/gorm"

// Guest represents a guest who can appear in multiple podcasts.
type Guest struct {
	gorm.Model
	Name     string    `gorm:"size:100;not null" json:"name"`
	Bio      string    `gorm:"type:text" json:"bio"`
	ImageURL string    `gorm:"size:2048" json:"image_url"`
	Podcasts []Podcast `gorm:"many2many:podcast_guests" json:"podcasts,omitempty"`
}
