package controllers

import (
	"errors"
	"log"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"podcast/internal/models"
	"podcast/internal/validator"
)

// GuestController handles guest profile requests.
type GuestController struct {
	db *gorm.DB
}

// NewGuestController creates a guest controller.
func NewGuestController(db *gorm.DB) *GuestController {
	return &GuestController{db: db}
}

// Create adds a guest profile.
func (controller *GuestController) Create(c fiber.Ctx) error {
	var input validator.GuestInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	input.Name = strings.TrimSpace(input.Name)
	input.ImageURL = strings.TrimSpace(input.ImageURL)
	if err := validator.ValidateGuest(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	guest := models.Guest{Name: input.Name, Bio: strings.TrimSpace(input.Bio), ImageURL: input.ImageURL}
	if err := controller.db.Create(&guest).Error; err != nil {
		log.Printf("create guest: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not create guest"})
	}
	return c.Status(fiber.StatusCreated).JSON(guest)
}

// Update changes an existing guest profile.
func (controller *GuestController) Update(c fiber.Ctx) error {
	guestID, err := parseGuestID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid guest id"})
	}

	var guest models.Guest
	if err := controller.db.First(&guest, guestID).Error; err != nil {
		return controller.writeGuestError(c, err, "get guest", "could not get guest")
	}

	var input validator.GuestInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}
	input.Name = strings.TrimSpace(input.Name)
	input.ImageURL = strings.TrimSpace(input.ImageURL)
	if err := validator.ValidateGuest(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := controller.db.Model(&guest).Updates(map[string]any{
		"name":      input.Name,
		"bio":       strings.TrimSpace(input.Bio),
		"image_url": input.ImageURL,
	}).Error; err != nil {
		log.Printf("update guest: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update guest"})
	}
	if err := controller.db.First(&guest, guestID).Error; err != nil {
		log.Printf("reload updated guest: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not get updated guest"})
	}
	return c.JSON(guest)
}

// GetAll returns active guest profiles.
func (controller *GuestController) GetAll(c fiber.Ctx) error {
	guests := make([]models.Guest, 0)
	if err := controller.db.Order("name ASC").Find(&guests).Error; err != nil {
		log.Printf("list guests: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not list guests"})
	}
	return c.JSON(guests)
}

// GetByID returns one active guest profile.
func (controller *GuestController) GetByID(c fiber.Ctx) error {
	guestID, err := parseGuestID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid guest id"})
	}
	var guest models.Guest
	if err := controller.db.First(&guest, guestID).Error; err != nil {
		return controller.writeGuestError(c, err, "get guest", "could not get guest")
	}
	return c.JSON(guest)
}

// Delete soft-deletes a guest profile.
func (controller *GuestController) Delete(c fiber.Ctx) error {
	guestID, err := parseGuestID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid guest id"})
	}
	result := controller.db.Delete(&models.Guest{}, guestID)
	if result.Error != nil {
		log.Printf("delete guest: %v", result.Error)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not delete guest"})
	}
	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "guest not found"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// writeGuestError maps missing records to 404 and logs other database errors.
func (controller *GuestController) writeGuestError(c fiber.Ctx, err error, operation, message string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "guest not found"})
	}
	log.Printf("%s: %v", operation, err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": message})
}

// parseGuestID validates and converts the guest ID from the route.
func parseGuestID(c fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 || id > uint64(^uint(0)) {
		return 0, errors.New("invalid guest id")
	}
	return uint(id), nil
}
