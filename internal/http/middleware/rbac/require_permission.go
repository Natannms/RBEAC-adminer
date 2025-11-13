package rbac

import (
    "github.com/gofiber/fiber/v2"
)

func RequirePermission(requiredPermissions ...string) fiber.Handler {
    return func(c *fiber.Ctx) error {

        authCtx, ok := GetAuthContext(c)
        if !ok || authCtx.UserID == "" {
            return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
        }

        if authCtx.OrganizationID == "" {
            return fiber.NewError(fiber.StatusBadRequest, "organization not loaded")
        }

        permSet := make(map[string]bool)
        for _, p := range authCtx.Permissions {
            permSet[p] = true
        }

        for _, rp := range requiredPermissions {
            if permSet[rp] {
                return c.Next()
            }
        }

        return fiber.NewError(fiber.StatusForbidden, "required permission denied")
    }
}

