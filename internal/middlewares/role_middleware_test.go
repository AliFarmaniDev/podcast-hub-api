package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

// TestRequireRole checks unauthenticated, regular-user, and admin access.
func TestRequireRole(t *testing.T) {
	tests := []struct {
		name       string
		role       string
		statusCode int
	}{
		{name: "missing role", role: "", statusCode: fiber.StatusUnauthorized},
		{name: "regular user", role: "user", statusCode: fiber.StatusForbidden},
		{name: "admin", role: "admin", statusCode: fiber.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			app.Get("/", func(c fiber.Ctx) error {
				c.Locals("userRole", tt.role)
				return c.Next()
			}, RequireRole("admin"), func(c fiber.Ctx) error {
				return c.SendStatus(fiber.StatusOK)
			})

			response, err := app.Test(httptest.NewRequest(http.MethodGet, "/", nil))
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer response.Body.Close()

			if response.StatusCode != tt.statusCode {
				t.Fatalf("got status %d, want %d", response.StatusCode, tt.statusCode)
			}
		})
	}
}
