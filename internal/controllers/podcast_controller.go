package controllers

import (
	"errors"
	"log"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"podcast/internal/models"
	"podcast/internal/pagination"
	"podcast/internal/validator"
)

// Podcast reference errors distinguish invalid relations from database failures.
var (
	errPodcastReferenceNotFound = errors.New("podcast user, category, or guest not found")
	errDuplicatePodcastGuestIDs = errors.New("guest_ids must not contain duplicates")
)

// PodcastController handles podcast requests.
type PodcastController struct {
	db *gorm.DB
}

// NewPodcastController creates a podcast controller.
func NewPodcastController(db *gorm.DB) *PodcastController {
	return &PodcastController{db: db}
}

// Create adds a podcast.
func (controller *PodcastController) Create(c fiber.Ctx) error {
	var input validator.PodcastInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	input.Title = strings.TrimSpace(input.Title)
	input.CoverImageURL = strings.TrimSpace(input.CoverImageURL)
	if err := validator.ValidatePodcast(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	guests, err := controller.validateReferences(input)
	if err != nil {
		return controller.writeReferenceError(c, err)
	}

	podcast := models.Podcast{
		Title:         input.Title,
		Description:   input.Description,
		CoverImageURL: input.CoverImageURL,
		UserID:        input.UserID,
		CategoryID:    input.CategoryID,
	}
	if err := controller.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&podcast).Error; err != nil {
			return err
		}
		return tx.Model(&podcast).Association("Guests").Replace(guests)
	}); err != nil {
		log.Printf("create podcast: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not create podcast"})
	}

	if err := controller.db.Preload("User").Preload("Category").Preload("Guests").First(&podcast, podcast.ID).Error; err != nil {
		log.Printf("reload created podcast: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not get created podcast"})
	}
	return c.Status(fiber.StatusCreated).JSON(podcast)
}

// Update changes a podcast.
func (controller *PodcastController) Update(c fiber.Ctx) error {
	podcastID, err := parsePodcastID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid podcast id"})
	}

	var podcast models.Podcast
	if err := controller.db.First(&podcast, podcastID).Error; err != nil {
		return controller.writeNotFoundOrInternalError(c, err, "get podcast", "could not get podcast")
	}

	var input validator.PodcastInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	input.Title = strings.TrimSpace(input.Title)
	input.CoverImageURL = strings.TrimSpace(input.CoverImageURL)
	if err := validator.ValidatePodcast(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	guests, err := controller.validateReferences(input)
	if err != nil {
		return controller.writeReferenceError(c, err)
	}

	updates := map[string]any{
		"title":           input.Title,
		"description":     input.Description,
		"cover_image_url": input.CoverImageURL,
		"user_id":         input.UserID,
		"category_id":     input.CategoryID,
	}
	if err := controller.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&podcast).Updates(updates).Error; err != nil {
			return err
		}
		return tx.Model(&podcast).Association("Guests").Replace(guests)
	}); err != nil {
		log.Printf("update podcast: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update podcast"})
	}

	if err := controller.db.Preload("User").Preload("Category").Preload("Guests").First(&podcast, podcastID).Error; err != nil {
		log.Printf("reload updated podcast: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not get updated podcast"})
	}
	return c.JSON(podcast)
}

// GetAll returns all active podcasts.
func (controller *PodcastController) GetAll(c fiber.Ctx) error {
	params, err := pagination.Parse(c.Query("page"), c.Query("limit"), c.Query("q"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	query := controller.db.Model(&models.Podcast{})
	if params.Query != "" {
		// ILIKE provides case-insensitive search in PostgreSQL.
		search := "%" + params.Query + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", search, search)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Printf("count podcasts: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not count podcasts"})
	}

	podcasts := make([]models.Podcast, 0)
	if err := query.Preload("User").Preload("Category").Preload("Guests").
		Order("created_at DESC, id DESC").
		Offset(params.Offset).
		Limit(params.Limit).
		Find(&podcasts).Error; err != nil {
		log.Printf("list podcasts: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not list podcasts"})
	}

	return c.JSON(fiber.Map{
		"data":       podcasts,
		"pagination": pagination.NewMetadata(params, total),
	})
}

// GetByID returns one active podcast.
func (controller *PodcastController) GetByID(c fiber.Ctx) error {
	podcastID, err := parsePodcastID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid podcast id"})
	}

	var podcast models.Podcast
	if err := controller.db.Preload("User").Preload("Category").Preload("Guests").First(&podcast, podcastID).Error; err != nil {
		return controller.writeNotFoundOrInternalError(c, err, "get podcast", "could not get podcast")
	}
	return c.JSON(podcast)
}

// Delete soft-deletes a podcast.
func (controller *PodcastController) Delete(c fiber.Ctx) error {
	podcastID, err := parsePodcastID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid podcast id"})
	}

	result := controller.db.Delete(&models.Podcast{}, podcastID)
	if result.Error != nil {
		log.Printf("delete podcast: %v", result.Error)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not delete podcast"})
	}
	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "podcast not found"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// validateReferences checks the podcast's owner, category, and guest relations.
func (controller *PodcastController) validateReferences(input validator.PodcastInput) ([]models.Guest, error) {
	var user models.User
	if err := controller.db.Select("id").First(&user, input.UserID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errPodcastReferenceNotFound
		}
		return nil, err
	}

	var category models.Category
	if err := controller.db.Select("id").First(&category, input.CategoryID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errPodcastReferenceNotFound
		}
		return nil, err
	}

	seenGuestIDs := make(map[uint]struct{}, len(input.GuestIDs))
	for _, guestID := range input.GuestIDs {
		if _, exists := seenGuestIDs[guestID]; exists {
			return nil, errDuplicatePodcastGuestIDs
		}
		seenGuestIDs[guestID] = struct{}{}
	}

	guests := make([]models.Guest, 0, len(input.GuestIDs))
	if len(input.GuestIDs) == 0 {
		return guests, nil
	}
	if err := controller.db.Where("id IN ?", input.GuestIDs).Find(&guests).Error; err != nil {
		return nil, err
	}
	if len(guests) != len(input.GuestIDs) {
		return nil, errPodcastReferenceNotFound
	}
	return guests, nil
}

// writeReferenceError maps missing relations to a client error.
func (controller *PodcastController) writeReferenceError(c fiber.Ctx, err error) error {
	if errors.Is(err, errPodcastReferenceNotFound) || errors.Is(err, errDuplicatePodcastGuestIDs) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	log.Printf("validate podcast references: %v", err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not validate podcast references"})
}

// writeNotFoundOrInternalError maps missing records to 404 and logs other errors.
func (controller *PodcastController) writeNotFoundOrInternalError(c fiber.Ctx, err error, operation, message string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "podcast not found"})
	}
	log.Printf("%s: %v", operation, err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": message})
}

// parsePodcastID validates and converts the podcast ID from the route.
func parsePodcastID(c fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 || id > uint64(^uint(0)) {
		return 0, errors.New("invalid podcast id")
	}
	return uint(id), nil
}
