package factory

import (
	"fmt"
	"strings"

	"podcast/internal/models"
)

const (
	UserCount     = 30
	AdminCount    = 5
	CategoryCount = 20
	PodcastCount  = 100
)

var categoryTopics = []string{
	"Technology", "Business", "Health", "History", "Science",
	"Education", "Comedy", "News", "Sports", "Arts",
	"Music", "Culture", "Politics", "Society", "Finance",
	"Travel", "Food", "Fiction", "Philosophy", "Nature",
}

func NewUser(index int, passwordHash string) models.User {
	roleName := "User"
	role := models.RoleUser
	emailPrefix := "user"
	if index <= AdminCount {
		roleName = "Admin"
		role = models.RoleAdmin
		emailPrefix = "admin"
	}

	return models.User{
		Name:         fmt.Sprintf("Seed %s %02d", roleName, index),
		Email:        fmt.Sprintf("seed-%s-%02d@example.test", emailPrefix, index),
		PasswordHash: passwordHash,
		Role:         role,
	}
}

func NewCategory(index int) models.Category {
	topic := categoryTopics[(index-1)%len(categoryTopics)]
	return models.Category{
		Name:        "Seed " + topic,
		Description: "Sample category for " + strings.ToLower(topic) + " podcasts.",
	}
}

func NewPodcast(index int, userID, categoryID uint) models.Podcast {
	topic := categoryTopics[(index-1)%len(categoryTopics)]
	return models.Podcast{
		Title:         fmt.Sprintf("Seed %s Podcast %03d", topic, index),
		Description:   fmt.Sprintf("A sample podcast about %s.", strings.ToLower(topic)),
		CoverImageURL: fmt.Sprintf("https://example.test/podcasts/%03d.jpg", index),
		UserID:        userID,
		CategoryID:    categoryID,
	}
}
