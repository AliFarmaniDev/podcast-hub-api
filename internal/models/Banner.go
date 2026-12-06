package models

import "gorm.io/gorm"

// Banner stores the single landing page banner managed by administrators.
type Banner struct {
	gorm.Model
	Title    string `gorm:"size:200;not null" json:"title"`
	Subtitle string `gorm:"type:text" json:"subtitle"`
	ImageURL string `gorm:"size:2048;not null" json:"image_url"`
	LinkURL  string `gorm:"size:2048" json:"link_url"`
}
