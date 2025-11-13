package middleware

import (
    "strings"

    "github.com/gofiber/fiber/v2"

    "github.com/valeai/multitenant-auth-service/internal/http/middleware/rbac"
)

type ClerkAuthMiddleware struct {
    validator rbac.TokenValidator
}

func NewClerkAuthMiddleware(v rbac.TokenValidator) *ClerkAuthMiddleware {
    return &ClerkAuthMiddleware{validator: v}
}

func (m *ClerkAuthMiddleware) RequireAuthenticatedUser() fiber.Handler {
    return func(c *fiber.Ctx) error {
        authHeader := c.Get("Authorization")
        if authHeader == "" {
            return fiber.ErrUnauthorized
        }

        parts := strings.Split(authHeader, " ")
        if len(parts) != 2 || parts[0] != "Bearer" {
            return fiber.NewError(fiber.StatusUnauthorized, "invalid authorization header")
        }

        token := parts[1]

        claims, err := m.validator.Validate(token)
        if err != nil {
            return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
        }

        userID := claims.Subject
        if userID == "" {
            return fiber.NewError(fiber.StatusUnauthorized, "invalid user id")
        }

        authCtx := &rbac.AuthContext{
            UserID:      userID,
            Roles:       []string{},
            Permissions: []string{},
        }

        rbac.SetAuthContext(c, authCtx)

        return c.Next()
    }
}

