package rbac

import (
    "github.com/gofiber/fiber/v2"
)

type Claims struct {
    Subject string
}

type TokenValidator interface {
    Validate(token string) (*Claims, error)
}

type ClerkAuthMiddleware struct {
    Validator TokenValidator
}

func NewClerkAuthMiddleware(validator TokenValidator) *ClerkAuthMiddleware {
    return &ClerkAuthMiddleware{Validator: validator}
}

func (m *ClerkAuthMiddleware) RequireAuthenticatedUser() fiber.Handler {
    return func(c *fiber.Ctx) error {
        token := c.Get("Authorization")
        if token == "" {
            return fiber.ErrUnauthorized
        }

        claims, err := m.Validator.Validate(token)
        if err != nil {
            return fiber.NewError(fiber.StatusUnauthorized, "invalid token")
        }

        userID := claims.Subject
        if userID == "" {
            return fiber.NewError(fiber.StatusUnauthorized, "invalid user id")
        }

        authCtx := &AuthContext{
            UserID:         userID,
            OrganizationID: "",
            Roles:          []string{},
            Permissions:    []string{},
        }

        SetAuthContext(c, authCtx)
        return c.Next()
    }
}
