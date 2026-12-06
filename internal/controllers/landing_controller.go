package controllers

import (
	"errors"
	"log"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"podcast/internal/models"
)

// Landing list sizes keep the public response small and predictable.
const (
	landingPodcastLimit = 6
	landingGuestLimit   = 10
)

// LandingController builds the data shown on the public landing page.
type LandingController struct {
	db *gorm.DB
}

// NewLandingController creates a landing page controller.
func NewLandingController(db *gorm.DB) *LandingController {
	return &LandingController{db: db}
}

// landingResponse defines the public landing page response shape.
type landingResponse struct {
	Banner         *models.Banner   `json:"banner"`
	RecentPodcasts []models.Podcast `json:"recent_podcasts"`
	Guests         []models.Guest   `json:"guests"`
}

// Get returns the banner, recent podcasts, and guest list for the landing page.
func (controller *LandingController) Get(c fiber.Ctx) error {
	response := landingResponse{
		RecentPodcasts: make([]models.Podcast, 0),
		Guests:         make([]models.Guest, 0),
	}

	var banner models.Banner
	if err := controller.db.First(&banner, landingBannerID).Error; err == nil {
		response.Banner = &banner
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("load landing banner: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not load landing page"})
	}

	if err := controller.db.Preload("User").Preload("Category").Preload("Guests").
		Order("created_at DESC, id DESC").
		Limit(landingPodcastLimit).
		Find(&response.RecentPodcasts).Error; err != nil {
		log.Printf("load landing podcasts: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not load landing page"})
	}

	if err := controller.db.Order("name ASC").
		Limit(landingGuestLimit).
		Find(&response.Guests).Error; err != nil {
		log.Printf("load landing guests: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not load landing page"})
	}

	return c.JSON(response)
}
