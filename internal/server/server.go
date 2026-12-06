package server

import (
	"log"
	"os"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"podcast/internal/controllers"
	"podcast/internal/routes"
)

// Start configures authentication, registers routes, and serves the API.
func Start(db *gorm.DB) error {
	auth, err := resolveAuthConfig(os.Getenv("APP_ENV"), os.Getenv("DEV_PUBLIC_READS"), os.Getenv("JWT_SECRET"))
	if err != nil {
		return err
	}
	if auth.publicReads {
		log.Print("WARNING: unauthenticated read routes are enabled for development")
	}

	userController, err := controllers.NewUserController(db, os.Getenv("JWT_SECRET"), auth.jwtEnabled)
	if err != nil {
		return err
	}

	app := fiber.New()
	podcastController := controllers.NewPodcastController(db)
	categoryController := controllers.NewCategoryController(db)
	favoriteController := controllers.NewFavoriteController(db)
	bannerController := controllers.NewBannerController(db)
	guestController := controllers.NewGuestController(db)
	landingController := controllers.NewLandingController(db)
	routes.Register(app, userController, podcastController, categoryController, favoriteController, bannerController, guestController, landingController, auth.publicReads)

	return app.Listen(":" + envOrDefault("PORT", "3000"))
}

// envOrDefault reads a non-empty environment value or returns its fallback.
func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
