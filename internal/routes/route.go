package routes

import (
	"github.com/gofiber/fiber/v3"

	"podcast/internal/controllers"
	"podcast/internal/middlewares"
	"podcast/internal/models"
)

// Register attaches public, admin, and authenticated-user routes to the app.
func Register(app *fiber.App, users *controllers.UserController, podcasts *controllers.PodcastController, categories *controllers.CategoryController, favorites *controllers.FavoriteController, banners *controllers.BannerController, guests *controllers.GuestController, landing *controllers.LandingController, publicReads bool) {
	// Expose basic service status without requiring authentication.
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
	app.Get("/landing", landing.Get)

	app.Post("/users", users.Create)
	app.Post("/auth/login", users.Login)

	registerAdminRead(app, users, publicReads, "/users", users.GetAll)
	registerAdminRead(app, users, publicReads, "/users/:id", users.GetByID)

	// Only authenticated admins can change users.
	adminUsers := app.Group("/users", users.Authenticate(), middlewares.RequireRole(models.RoleAdmin))
	adminUsers.Delete("/", users.DeleteAll)
	adminUsers.Delete("/:id", users.DeleteByID)

	registerAdminRead(app, users, publicReads, "/podcasts", podcasts.GetAll)
	registerAdminRead(app, users, publicReads, "/podcasts/:id", podcasts.GetByID)

	// Only authenticated admins can change podcasts.
	adminPodcasts := app.Group("/podcasts", users.Authenticate(), middlewares.RequireRole(models.RoleAdmin))
	adminPodcasts.Post("/", podcasts.Create)
	adminPodcasts.Put("/:id", podcasts.Update)
	adminPodcasts.Delete("/:id", podcasts.Delete)

	// Regular users can manage their own favorite podcasts.
	userFavorites := app.Group("/favorites", users.Authenticate(), middlewares.RequireRole(models.RoleUser))
	userFavorites.Get("/", favorites.GetAll)
	userFavorites.Post("/:id", favorites.Add)
	userFavorites.Delete("/:id", favorites.Remove)

	adminGuests := app.Group("/guests", users.Authenticate(), middlewares.RequireRole(models.RoleAdmin))
	adminGuests.Get("/", guests.GetAll)
	adminGuests.Get("/:id", guests.GetByID)
	adminGuests.Post("/", guests.Create)
	adminGuests.Put("/:id", guests.Update)
	adminGuests.Delete("/:id", guests.Delete)

	adminBanner := app.Group("/admin/banner", users.Authenticate(), middlewares.RequireRole(models.RoleAdmin))
	adminBanner.Get("/", banners.Get)
	adminBanner.Put("/", banners.Update)
	adminBanner.Delete("/", banners.Delete)

	registerAdminRead(app, users, publicReads, "/categories", categories.GetAll)
	registerAdminRead(app, users, publicReads, "/categories/:id", categories.GetByID)

	// Only authenticated admins can change categories.
	adminCategories := app.Group("/categories", users.Authenticate(), middlewares.RequireRole(models.RoleAdmin))
	adminCategories.Post("/", categories.Create)
	adminCategories.Put("/:id", categories.Update)
	adminCategories.Delete("/:id", categories.Delete)
}

// registerAdminRead optionally exposes a read route in development mode.
func registerAdminRead(app *fiber.App, users *controllers.UserController, publicReads bool, path string, handler fiber.Handler) {
	if publicReads {
		app.Get(path, handler)
		return
	}
	app.Get(path, users.Authenticate(), middlewares.RequireRole(models.RoleAdmin), handler)
}
