package controllers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"podcast/internal/middlewares"
	"podcast/internal/models"
)

// TestFavoriteRoutes covers favorite management and access restrictions.
func TestFavoriteRoutes(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:favorites_test?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get test database connection: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close test database: %v", err)
		}
	})
	sqlDB.SetMaxOpenConns(1)

	if err := db.AutoMigrate(&models.User{}, &models.Category{}, &models.Podcast{}, &models.Guest{}, &models.Banner{}); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	users := []models.User{
		{Name: "User One", Email: "user-one@example.test", PasswordHash: "unused", Role: models.RoleUser},
		{Name: "User Two", Email: "user-two@example.test", PasswordHash: "unused", Role: models.RoleUser},
	}
	for i := range users {
		if err := db.Create(&users[i]).Error; err != nil {
			t.Fatalf("create test user: %v", err)
		}
	}
	category := models.Category{Name: "Test Category"}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create test category: %v", err)
	}
	podcast := models.Podcast{
		Title:      "Test Podcast",
		UserID:     users[0].ID,
		CategoryID: category.ID,
	}
	if err := db.Create(&podcast).Error; err != nil {
		t.Fatalf("create test podcast: %v", err)
	}

	favorites := NewFavoriteController(db)
	app := fiber.New()
	testIdentity := func(c fiber.Ctx) error {
		userID, err := strconv.ParseUint(c.Get("X-Test-User-ID"), 10, 64)
		if err != nil || userID == 0 {
			return c.SendStatus(fiber.StatusUnauthorized)
		}
		c.Locals("userID", uint(userID))
		c.Locals("userRole", c.Get("X-Test-Role"))
		return c.Next()
	}
	app.Get("/favorites", testIdentity, middlewares.RequireRole(models.RoleUser), favorites.GetAll)
	app.Post("/favorites/:id", testIdentity, middlewares.RequireRole(models.RoleUser), favorites.Add)
	app.Delete("/favorites/:id", testIdentity, middlewares.RequireRole(models.RoleUser), favorites.Remove)

	request := func(method, path string, userID uint, role string) *http.Response {
		t.Helper()
		req := httptest.NewRequest(method, path, nil)
		if userID > 0 {
			req.Header.Set("X-Test-User-ID", strconv.FormatUint(uint64(userID), 10))
		}
		req.Header.Set("X-Test-Role", role)
		response, err := app.Test(req)
		if err != nil {
			t.Fatalf("send %s %s: %v", method, path, err)
		}
		return response
	}

	response := request(http.MethodPost, "/favorites/"+strconv.FormatUint(uint64(podcast.ID), 10), users[0].ID, models.RoleUser)
	if response.StatusCode != fiber.StatusCreated {
		response.Body.Close()
		t.Fatalf("add favorite status = %d, want %d", response.StatusCode, fiber.StatusCreated)
	}
	response.Body.Close()

	response = request(http.MethodPost, "/favorites/"+strconv.FormatUint(uint64(podcast.ID), 10), users[0].ID, models.RoleUser)
	if response.StatusCode != fiber.StatusCreated {
		response.Body.Close()
		t.Fatalf("add duplicate favorite status = %d, want %d", response.StatusCode, fiber.StatusCreated)
	}
	response.Body.Close()

	response = request(http.MethodGet, "/favorites", users[0].ID, models.RoleUser)
	var userFavorites []models.Podcast
	if err := json.NewDecoder(response.Body).Decode(&userFavorites); err != nil {
		response.Body.Close()
		t.Fatalf("decode favorite list: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != fiber.StatusOK || len(userFavorites) != 1 || userFavorites[0].ID != podcast.ID {
		t.Fatalf("favorite list = %#v, status %d; want one matching podcast and status %d", userFavorites, response.StatusCode, fiber.StatusOK)
	}

	response = request(http.MethodGet, "/favorites", users[1].ID, models.RoleUser)
	var otherUserFavorites []models.Podcast
	if err := json.NewDecoder(response.Body).Decode(&otherUserFavorites); err != nil {
		response.Body.Close()
		t.Fatalf("decode other user's favorite list: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != fiber.StatusOK || len(otherUserFavorites) != 0 {
		t.Fatalf("other user's favorites = %#v, status %d; want an empty list and status %d", otherUserFavorites, response.StatusCode, fiber.StatusOK)
	}

	response = request(http.MethodGet, "/favorites", users[0].ID, models.RoleAdmin)
	if response.StatusCode != fiber.StatusForbidden {
		response.Body.Close()
		t.Fatalf("admin favorite access status = %d, want %d", response.StatusCode, fiber.StatusForbidden)
	}
	response.Body.Close()

	response = request(http.MethodDelete, "/favorites/"+strconv.FormatUint(uint64(podcast.ID), 10), users[0].ID, models.RoleUser)
	if response.StatusCode != fiber.StatusNoContent {
		response.Body.Close()
		t.Fatalf("remove favorite status = %d, want %d", response.StatusCode, fiber.StatusNoContent)
	}
	response.Body.Close()

	response = request(http.MethodGet, "/favorites", users[0].ID, models.RoleUser)
	var remainingFavorites []models.Podcast
	if err := json.NewDecoder(response.Body).Decode(&remainingFavorites); err != nil {
		response.Body.Close()
		t.Fatalf("decode favorites after removal: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != fiber.StatusOK || len(remainingFavorites) != 0 {
		t.Fatalf("favorites after removal = %#v, status %d; want an empty list", remainingFavorites, response.StatusCode)
	}

	response = request(http.MethodGet, "/favorites", 0, models.RoleUser)
	if response.StatusCode != fiber.StatusUnauthorized {
		response.Body.Close()
		t.Fatalf("unauthenticated favorite access status = %d, want %d", response.StatusCode, fiber.StatusUnauthorized)
	}
	response.Body.Close()
}
