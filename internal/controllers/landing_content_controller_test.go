package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"podcast/internal/models"
)

// TestLandingContentManagement covers banner upserts and guest CRUD.
func TestLandingContentManagement(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:landing_content_test?mode=memory&cache=shared"), &gorm.Config{})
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

	banners := NewBannerController(db)
	guests := NewGuestController(db)
	app := fiber.New()
	app.Get("/admin/banner", banners.Get)
	app.Put("/admin/banner", banners.Update)
	app.Delete("/admin/banner", banners.Delete)
	app.Post("/guests", guests.Create)
	app.Get("/guests/:id", guests.GetByID)
	app.Put("/guests/:id", guests.Update)
	app.Delete("/guests/:id", guests.Delete)

	sendJSON := func(method, path, body string) *http.Response {
		t.Helper()
		request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := app.Test(request)
		if err != nil {
			t.Fatalf("send %s %s: %v", method, path, err)
		}
		return response
	}

	response := sendJSON(http.MethodPut, "/admin/banner", `{
		"title":"Landing banner",
		"subtitle":"A welcome message",
		"image_url":"https://example.test/banner.jpg",
		"link_url":"https://example.test/podcasts"
	}`)
	var banner models.Banner
	if err := json.NewDecoder(response.Body).Decode(&banner); err != nil {
		response.Body.Close()
		t.Fatalf("decode created banner: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != fiber.StatusOK || banner.ID != landingBannerID || banner.Title != "Landing banner" {
		t.Fatalf("banner response status %d and value %#v", response.StatusCode, banner)
	}

	response = sendJSON(http.MethodPut, "/admin/banner", `{
		"title":"Updated banner",
		"image_url":"https://example.test/updated.jpg"
	}`)
	response.Body.Close()
	var bannerCount int64
	if err := db.Model(&models.Banner{}).Count(&bannerCount).Error; err != nil {
		t.Fatalf("count banners: %v", err)
	}
	if response.StatusCode != fiber.StatusOK || bannerCount != 1 {
		t.Fatalf("banner update status %d, rows %d; want one banner", response.StatusCode, bannerCount)
	}

	response = sendJSON(http.MethodPost, "/guests", `{
		"name":"Guest One",
		"bio":"A podcast guest",
		"image_url":"https://example.test/guest.jpg"
	}`)
	var guest models.Guest
	if err := json.NewDecoder(response.Body).Decode(&guest); err != nil {
		response.Body.Close()
		t.Fatalf("decode created guest: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != fiber.StatusCreated || guest.ID == 0 || guest.Name != "Guest One" {
		t.Fatalf("guest create status %d and value %#v", response.StatusCode, guest)
	}

	response = sendJSON(http.MethodPut, fmt.Sprintf("/guests/%d", guest.ID), `{
		"name":"Updated Guest",
		"bio":"Updated bio"
	}`)
	var updatedGuest models.Guest
	if err := json.NewDecoder(response.Body).Decode(&updatedGuest); err != nil {
		response.Body.Close()
		t.Fatalf("decode updated guest: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != fiber.StatusOK || updatedGuest.Name != "Updated Guest" {
		t.Fatalf("guest update status %d and value %#v", response.StatusCode, updatedGuest)
	}

	response = sendJSON(http.MethodDelete, fmt.Sprintf("/guests/%d", guest.ID), "")
	response.Body.Close()
	if response.StatusCode != fiber.StatusNoContent {
		t.Fatalf("guest delete status = %d, want %d", response.StatusCode, fiber.StatusNoContent)
	}

	response = sendJSON(http.MethodDelete, "/admin/banner", "")
	response.Body.Close()
	if response.StatusCode != fiber.StatusNoContent {
		t.Fatalf("banner delete status = %d, want %d", response.StatusCode, fiber.StatusNoContent)
	}
}
