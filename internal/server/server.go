package server

import (
	"os"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"podcast/internal/controllers"
	"podcast/internal/routes"
)

func Start(db *gorm.DB) error {
	userController, err := controllers.NewUserController(db, os.Getenv("JWT_SECRET"))
	if err != nil {
		return err
	}

	app := fiber.New()
	podcastController := controllers.NewPodcastController(db)
	categoryController := controllers.NewCategoryController(db)
	routes.Register(app, userController, podcastController, categoryController)

	return app.Listen(":" + envOrDefault("PORT", "3000"))
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}
