package routes

import (
	"github.com/gofiber/fiber/v3"

	"podcast/internal/controllers"
	"podcast/internal/middlewares"
	"podcast/internal/models"
)

func Register(app *fiber.App, users *controllers.UserController, podcasts *controllers.PodcastController) {
	app.Get("/", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Server is running",
		})
	})

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		})
	})

	app.Post("/users", users.Create)
	app.Post("/auth/login", users.Login)

	// Only authenticated admins can manage users.
	adminUsers := app.Group("/users", users.Authenticate(), middlewares.RequireRole(models.RoleAdmin))
	adminUsers.Get("/", users.GetAll)
	adminUsers.Get("/:id", users.GetByID)
	adminUsers.Delete("/", users.DeleteAll)
	adminUsers.Delete("/:id", users.DeleteByID)

	// Only authenticated admins can manage podcasts.
	adminPodcasts := app.Group("/podcasts", users.Authenticate(), middlewares.RequireRole(models.RoleAdmin))
	adminPodcasts.Post("/", podcasts.Create)
	adminPodcasts.Put("/:id", podcasts.Update)
	adminPodcasts.Get("/", podcasts.GetAll)
	adminPodcasts.Get("/:id", podcasts.GetByID)
	adminPodcasts.Delete("/:id", podcasts.Delete)
}
