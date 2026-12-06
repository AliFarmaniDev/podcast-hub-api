package controllers

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"podcast/internal/models"
)

// FavoriteController handles user favorite requests.
type FavoriteController struct {
	db *gorm.DB
}

// NewFavoriteController creates a favorite controller.
func NewFavoriteController(db *gorm.DB) *FavoriteController {
	return &FavoriteController{db: db}
}

// Add adds a podcast to the authenticated user's favorites.
func (controller *FavoriteController) Add(c fiber.Ctx) error {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authentication is required"})
	}

	podcastID, err := parsePodcastID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid podcast id"})
	}

	var podcast models.Podcast
	if err := controller.db.First(&podcast, podcastID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "podcast not found"})
		}
		log.Printf("get podcast for favorite: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not get podcast"})
	}

	user := models.User{Model: gorm.Model{ID: userID}}
	if err := controller.db.Model(&user).Association("FavoritePodcasts").Append(&podcast); err != nil {
		log.Printf("add podcast favorite: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not add podcast to favorites"})
	}

	return c.Status(fiber.StatusCreated).JSON(podcast)
}

// GetAll returns the authenticated user's favorite podcasts.
func (controller *FavoriteController) GetAll(c fiber.Ctx) error {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authentication is required"})
	}

	podcasts := make([]models.Podcast, 0)
	// Join by the authenticated user so favorites never cross account boundaries.
	err := controller.db.Model(&models.Podcast{}).
		Joins("JOIN user_favorite_podcasts ON user_favorite_podcasts.podcast_id = podcasts.id").
		Where("user_favorite_podcasts.user_id = ?", userID).
		Preload("User").
		Preload("Category").
		Order("podcasts.created_at DESC, podcasts.id DESC").
		Find(&podcasts).Error
	if err != nil {
		log.Printf("list favorite podcasts: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not list favorite podcasts"})
	}

	return c.JSON(podcasts)
}

// Remove removes a podcast from the authenticated user's favorites.
func (controller *FavoriteController) Remove(c fiber.Ctx) error {
	userID, ok := authenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authentication is required"})
	}

	podcastID, err := parsePodcastID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid podcast id"})
	}

	var podcast models.Podcast
	if err := controller.db.First(&podcast, podcastID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "podcast not found"})
		}
		log.Printf("get podcast for favorite removal: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not get podcast"})
	}

	user := models.User{Model: gorm.Model{ID: userID}}
	if err := controller.db.Model(&user).Association("FavoritePodcasts").Delete(&podcast); err != nil {
		log.Printf("remove podcast favorite: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not remove podcast from favorites"})
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// authenticatedUserID reads the ID set by the authentication middleware.
func authenticatedUserID(c fiber.Ctx) (uint, bool) {
	userID, ok := c.Locals("userID").(uint)
	return userID, ok && userID > 0
}
