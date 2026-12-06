package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"podcast/internal/models"
)

// TestLandingAndPodcastGuestManagement checks landing limits and podcast guest relations.
func TestLandingAndPodcastGuestManagement(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:landing_api_test?mode=memory&cache=shared"), &gorm.Config{})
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

	user := models.User{Name: "Host", Email: "host@example.test", PasswordHash: "unused", Role: models.RoleUser}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create test user: %v", err)
	}
	category := models.Category{Name: "Test"}
	if err := db.Create(&category).Error; err != nil {
		t.Fatalf("create test category: %v", err)
	}

	guests := make([]models.Guest, 12)
	for i := range guests {
		guests[i] = models.Guest{Name: fmt.Sprintf("Guest %02d", i)}
		if err := db.Create(&guests[i]).Error; err != nil {
			t.Fatalf("create test guest: %v", err)
		}
	}

	for i := 0; i < 8; i++ {
		podcast := models.Podcast{
			Title:      fmt.Sprintf("Podcast %02d", i),
			UserID:     user.ID,
			CategoryID: category.ID,
			Model:      gorm.Model{CreatedAt: time.Now().Add(time.Duration(i) * time.Minute)},
		}
		if err := db.Create(&podcast).Error; err != nil {
			t.Fatalf("create test podcast: %v", err)
		}
		if err := db.Model(&podcast).Association("Guests").Append(&guests[i]); err != nil {
			t.Fatalf("associate podcast guest: %v", err)
		}
	}

	banner := models.Banner{
		Model:    gorm.Model{ID: landingBannerID},
		Title:    "Welcome",
		ImageURL: "https://example.test/banner.jpg",
	}
	if err := db.Create(&banner).Error; err != nil {
		t.Fatalf("create test banner: %v", err)
	}

	app := fiber.New()
	app.Get("/landing", NewLandingController(db).Get)
	podcastController := NewPodcastController(db)
	app.Post("/podcasts", podcastController.Create)
	app.Put("/podcasts/:id", podcastController.Update)

	response, err := app.Test(httptest.NewRequest(http.MethodGet, "/landing", nil))
	if err != nil {
		t.Fatalf("request landing page: %v", err)
	}
	var landing landingResponse
	if err := json.NewDecoder(response.Body).Decode(&landing); err != nil {
		response.Body.Close()
		t.Fatalf("decode landing response: %v", err)
	}
	response.Body.Close()

	if response.StatusCode != fiber.StatusOK {
		t.Fatalf("landing status = %d, want %d", response.StatusCode, fiber.StatusOK)
	}
	if landing.Banner == nil || landing.Banner.Title != "Welcome" {
		t.Fatalf("landing banner = %#v, want Welcome", landing.Banner)
	}
	if len(landing.RecentPodcasts) != landingPodcastLimit {
		t.Fatalf("recent podcasts = %d, want %d", len(landing.RecentPodcasts), landingPodcastLimit)
	}
	if landing.RecentPodcasts[0].Title != "Podcast 07" {
		t.Fatalf("recent podcasts = %d, first %q; want %d and Podcast 07",
			len(landing.RecentPodcasts), landing.RecentPodcasts[0].Title, landingPodcastLimit)
	}
	if len(landing.RecentPodcasts[0].Guests) != 1 || landing.RecentPodcasts[0].Guests[0].ID != guests[7].ID {
		t.Fatalf("recent podcast guests = %#v, want guest %d", landing.RecentPodcasts[0].Guests, guests[7].ID)
	}
	if len(landing.Guests) != landingGuestLimit {
		t.Fatalf("landing guests = %d, want %d", len(landing.Guests), landingGuestLimit)
	}
	if landing.Guests[0].Name != "Guest 00" || landing.Guests[9].Name != "Guest 09" {
		t.Fatalf("landing guests = %d, first %q, last %q; want %d guests from Guest 00 to Guest 09",
			len(landing.Guests), landing.Guests[0].Name, landing.Guests[9].Name, landingGuestLimit)
	}

	createBody, err := json.Marshal(map[string]any{
		"title":       "Guest API Podcast",
		"description": "A test podcast",
		"user_id":     user.ID,
		"category_id": category.ID,
		"guest_ids":   []uint{guests[0].ID, guests[1].ID},
	})
	if err != nil {
		t.Fatalf("encode podcast request: %v", err)
	}
	createRequest := httptest.NewRequest(http.MethodPost, "/podcasts", bytes.NewReader(createBody))
	createRequest.Header.Set("Content-Type", "application/json")
	response, err = app.Test(createRequest)
	if err != nil {
		t.Fatalf("create podcast request: %v", err)
	}
	var created models.Podcast
	if err := json.NewDecoder(response.Body).Decode(&created); err != nil {
		response.Body.Close()
		t.Fatalf("decode created podcast: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != fiber.StatusCreated || len(created.Guests) != 2 {
		t.Fatalf("created podcast status %d with %d guests; want %d with 2 guests",
			response.StatusCode, len(created.Guests), fiber.StatusCreated)
	}

	updateBody, err := json.Marshal(map[string]any{
		"title":       "Updated Guest API Podcast",
		"description": "Updated test podcast",
		"user_id":     user.ID,
		"category_id": category.ID,
		"guest_ids":   []uint{guests[2].ID},
	})
	if err != nil {
		t.Fatalf("encode podcast update: %v", err)
	}
	updateRequest := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/podcasts/%d", created.ID), bytes.NewReader(updateBody))
	updateRequest.Header.Set("Content-Type", "application/json")
	response, err = app.Test(updateRequest)
	if err != nil {
		t.Fatalf("update podcast request: %v", err)
	}
	var updated models.Podcast
	if err := json.NewDecoder(response.Body).Decode(&updated); err != nil {
		response.Body.Close()
		t.Fatalf("decode updated podcast: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != fiber.StatusOK || len(updated.Guests) != 1 || updated.Guests[0].ID != guests[2].ID {
		t.Fatalf("updated podcast status %d and guests %#v; want one guest %d",
			response.StatusCode, updated.Guests, guests[2].ID)
	}
}
