package rbac

import (
    "github.com/gofiber/fiber/v2"
)

func RequireRole(requiredRoles ...string) fiber.Handler {
    return func(c *fiber.Ctx) error {

        authCtx, ok := GetAuthContext(c)
        if !ok || authCtx.UserID == "" {
            return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
        }

        if authCtx.OrganizationID == "" {
            return fiber.NewError(fiber.StatusBadRequest, "organization not loaded")
        }

        userRoles := make(map[string]bool)
        for _, r := range authCtx.Roles {
            userRoles[r] = true
        }

        for _, rr := range requiredRoles {
            if userRoles[rr] {
                return c.Next()
            }
        }

        return fiber.NewError(fiber.StatusForbidden, "required role not allowed")
    }
}

