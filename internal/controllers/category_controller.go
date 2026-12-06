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

// CategoryController handles category requests.
type CategoryController struct {
	db *gorm.DB
}

// NewCategoryController creates a category controller.
func NewCategoryController(db *gorm.DB) *CategoryController {
	return &CategoryController{db: db}
}

// Create adds a category.
func (controller *CategoryController) Create(c fiber.Ctx) error {
	var input validator.CategoryInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	input.Name = strings.TrimSpace(input.Name)
	if err := validator.ValidateCategory(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	category := models.Category{
		Name:        input.Name,
		Description: input.Description,
	}
	if err := controller.db.Create(&category).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "category name already exists"})
		}
		log.Printf("create category: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not create category"})
	}

	return c.Status(fiber.StatusCreated).JSON(category)
}

// Update changes a category.
func (controller *CategoryController) Update(c fiber.Ctx) error {
	categoryID, err := parseCategoryID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid category id"})
	}

	var category models.Category
	if err := controller.db.First(&category, categoryID).Error; err != nil {
		return controller.writeNotFoundOrInternalError(c, err, "get category", "could not get category")
	}

	var input validator.CategoryInput
	if err := c.Bind().Body(&input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
	}

	input.Name = strings.TrimSpace(input.Name)
	if err := validator.ValidateCategory(input); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	if err := controller.db.Model(&category).Updates(map[string]any{
		"name":        input.Name,
		"description": input.Description,
	}).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "category name already exists"})
		}
		log.Printf("update category: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not update category"})
	}

	if err := controller.db.First(&category, categoryID).Error; err != nil {
		log.Printf("reload updated category: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not get updated category"})
	}
	return c.JSON(category)
}

// GetAll returns all active categories.
func (controller *CategoryController) GetAll(c fiber.Ctx) error {
	params, err := pagination.Parse(c.Query("page"), c.Query("limit"), c.Query("q"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	query := controller.db.Model(&models.Category{})
	if params.Query != "" {
		search := "%" + params.Query + "%"
		query = query.Where("name ILIKE ? OR description ILIKE ?", search, search)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		log.Printf("count categories: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not count categories"})
	}

	categories := make([]models.Category, 0)
	if err := query.Order("name ASC").
		Offset(params.Offset).
		Limit(params.Limit).
		Find(&categories).Error; err != nil {
		log.Printf("list categories: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not list categories"})
	}

	return c.JSON(fiber.Map{
		"data":       categories,
		"pagination": pagination.NewMetadata(params, total),
	})
}

// GetByID returns one active category.
func (controller *CategoryController) GetByID(c fiber.Ctx) error {
	categoryID, err := parseCategoryID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid category id"})
	}

	var category models.Category
	if err := controller.db.First(&category, categoryID).Error; err != nil {
		return controller.writeNotFoundOrInternalError(c, err, "get category", "could not get category")
	}
	return c.JSON(category)
}

// Delete soft-deletes a category.
func (controller *CategoryController) Delete(c fiber.Ctx) error {
	categoryID, err := parseCategoryID(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid category id"})
	}

	result := controller.db.Delete(&models.Category{}, categoryID)
	if result.Error != nil {
		log.Printf("delete category: %v", result.Error)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "could not delete category"})
	}
	if result.RowsAffected == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "category not found"})
	}
	return c.SendStatus(fiber.StatusNoContent)
}

// writeNotFoundOrInternalError maps missing records to 404 and logs other database errors.
func (controller *CategoryController) writeNotFoundOrInternalError(c fiber.Ctx, err error, operation, message string) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "category not found"})
	}
	log.Printf("%s: %v", operation, err)
	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": message})
}

// parseCategoryID validates and converts the category ID from the route.
func parseCategoryID(c fiber.Ctx) (uint, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 || id > uint64(^uint(0)) {
		return 0, errors.New("invalid category id")
	}
	return uint(id), nil
}
