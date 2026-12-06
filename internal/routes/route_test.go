package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"podcast/internal/controllers"
	"podcast/internal/models"
)

// TestLandingIsPublicAndContentManagementIsProtected checks route access.
func TestLandingIsPublicAndContentManagementIsProtected(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:landing_routes_test?mode=memory&cache=shared"), &gorm.Config{})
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
	users, err := controllers.NewUserController(db, "test-secret-with-at-least-32-characters", true)
	if err != nil {
		t.Fatalf("create user controller: %v", err)
	}

	app := fiber.New()
	Register(
		app,
		users,
		controllers.NewPodcastController(db),
		controllers.NewCategoryController(db),
		controllers.NewFavoriteController(db),
		controllers.NewBannerController(db),
		controllers.NewGuestController(db),
		controllers.NewLandingController(db),
		false,
	)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{name: "landing is public", method: http.MethodGet, path: "/landing", wantStatus: fiber.StatusOK},
		{name: "banner management requires admin", method: http.MethodGet, path: "/admin/banner", wantStatus: fiber.StatusUnauthorized},
		{name: "guest management requires admin", method: http.MethodGet, path: "/guests", wantStatus: fiber.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := app.Test(httptest.NewRequest(tt.method, tt.path, nil))
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			response.Body.Close()
			if response.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", response.StatusCode, tt.wantStatus)
			}
		})
	}
}
