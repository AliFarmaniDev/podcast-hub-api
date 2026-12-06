package middlewares

import "github.com/gofiber/fiber/v3"

// RequireRole blocks requests from users without the required role.
func RequireRole(requiredRole string) fiber.Handler {
	return func(c fiber.Ctx) error {
		currentRole, ok := c.Locals("userRole").(string)
		if !ok || currentRole == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authentication is required"})
		}
		if currentRole != requiredRole {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "insufficient role"})
		}
		return c.Next()
	}
}
