package seeder

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"podcast/internal/factory"
)

// Summary reports how many sample records were ensured.
type Summary struct {
	Users      int
	Admins     int
	Categories int
	Podcasts   int
}

// Seed inserts or restores deterministic sample records in one transaction.
func Seed(db *gorm.DB, seedPassword string) (Summary, error) {
	if strings.TrimSpace(seedPassword) == "" || len(seedPassword) < 8 || len(seedPassword) > 72 {
		return Summary{}, errors.New("SEED_PASSWORD must be between 8 and 72 bytes")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(seedPassword), bcrypt.DefaultCost)
	if err != nil {
		return Summary{}, fmt.Errorf("hash seed password: %w", err)
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		categoryIDs := make([]uint, factory.CategoryCount)
		for i := 1; i <= factory.CategoryCount; i++ {
			category := factory.NewCategory(i)
			if err := tx.Unscoped().
				Where("name = ?", category.Name).
				Assign(map[string]any{
					"description": category.Description,
					"deleted_at":  nil,
				}).
				FirstOrCreate(&category).Error; err != nil {
				return fmt.Errorf("seed category %q: %w", category.Name, err)
			}
			categoryIDs[i-1] = category.ID
		}

		userIDs := make([]uint, factory.UserCount)
		for i := 1; i <= factory.UserCount; i++ {
			user := factory.NewUser(i, string(passwordHash))
			if err := tx.Unscoped().
				Where("email = ?", user.Email).
				Assign(map[string]any{
					"name":          user.Name,
					"password_hash": user.PasswordHash,
					"role":          user.Role,
					"deleted_at":    nil,
				}).
				FirstOrCreate(&user).Error; err != nil {
				return fmt.Errorf("seed user %q: %w", user.Email, err)
			}
			userIDs[i-1] = user.ID
		}

		for i := 1; i <= factory.PodcastCount; i++ {
			userID := userIDs[(i-1)%len(userIDs)]
			categoryID := categoryIDs[(i-1)%len(categoryIDs)]
			podcast := factory.NewPodcast(i, userID, categoryID)
			if err := tx.Unscoped().
				Where("title = ? AND user_id = ? AND category_id = ?", podcast.Title, podcast.UserID, podcast.CategoryID).
				Assign(map[string]any{
					"description":     podcast.Description,
					"cover_image_url": podcast.CoverImageURL,
					"deleted_at":      nil,
				}).
				Attrs(podcast).
				FirstOrCreate(&podcast).Error; err != nil {
				return fmt.Errorf("seed podcast %q: %w", podcast.Title, err)
			}
		}

		return nil
	})
	if err != nil {
		return Summary{}, err
	}

	return Summary{
		Users:      factory.UserCount,
		Admins:     factory.AdminCount,
		Categories: factory.CategoryCount,
		Podcasts:   factory.PodcastCount,
	}, nil
}
