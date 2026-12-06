package controllers

import (
	"errors"
	"log"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"podcast/internal/models"
	"podcast/internal/validator"
)

// landingBannerID reserves one row for the active landing page banner.
const landingBannerID = 1

// BannerController manages the single landing page banner.
type BannerController struct {
	db *gorm.DB
}

// NewBannerController creates a banner controller.
func NewBannerController(db *gorm.DB) *BannerController {
	return &BannerController{db: db}
}

// Get returns the configured landing page banner.
func (controller *BannerController) Get(c fiber.Ctx) error {
	var banner models.Banner
	if err := controller.db.First(&banner, landingBannerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "banner not found"})
		}
		log.Printf("get landing banner: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not get banner"})
	}
	return c.JSON(banner)
}

// Update creates or replaces the single landing page banner.
func (controller *BannerController) Update(c fiber.Ctx) error {
	var input validator.BannerInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	input.Title = strings.TrimSpace(input.Title)
	input.ImageURL = strings.TrimSpace(input.ImageURL)
	input.LinkURL = strings.TrimSpace(input.LinkURL)
	if err := validator.ValidateBanner(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	banner := models.Banner{
		Model:    gorm.Model{ID: landingBannerID},
		Title:    input.Title,
		Subtitle: strings.TrimSpace(input.Subtitle),
		ImageURL: input.ImageURL,
		LinkURL:  input.LinkURL,
	}
	if err := controller.db.Unscoped().Save(&banner).Error; err != nil {
		log.Printf("save landing banner: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not save banner"})
	}
	return c.JSON(banner)
}

// Delete removes the configured landing page banner.
func (controller *BannerController) Delete(c fiber.Ctx) error {
	result := controller.db.Unscoped().Delete(&models.Banner{}, landingBannerID)
	if result.Error != nil {
		log.Printf("delete landing banner: %v", result.Error)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not delete banner"})
	}
	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "banner not found"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}
