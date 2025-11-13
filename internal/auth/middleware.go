package auth

import (
    "strings"
    "github.com/gofiber/fiber/v2"
)

func AuthMiddleware(jwtManager *JWTManager) fiber.Handler {
    return func(c *fiber.Ctx) error {
        authHeader := c.Get("Authorization")
        if authHeader == "" {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing Authorization header"})
        }
        token := strings.TrimPrefix(authHeader, "Bearer ")
        if token == "" {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid Authorization header"})
        }
        claims, err := jwtManager.Verify(token)
        if err != nil {
            return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid token"})
        }
        c.Locals("userID", claims.UserID)
        c.Locals("orgID", claims.OrganizationID)
        return c.Next()
    }
}

