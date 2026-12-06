package models

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	Name        string    `gorm:"size:100;not null;uniqueIndex" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	Podcasts    []Podcast `gorm:"foreignKey:CategoryID" json:"podcasts,omitempty"`
}
