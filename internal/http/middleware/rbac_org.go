package middleware

import (
    "github.com/gofiber/fiber/v2"
    rbacsvc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

func RequireOrgPermission(acs *rbacsvc.AccessControlService, permissionKey string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        userID, ok := c.Locals("userID").(int64)
        if !ok { return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "user not authenticated"}) }
        orgVal := c.Locals("orgID")
        if orgVal == nil { return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "organization context not provided"}) }
        orgID, ok := orgVal.(uint)
        if !ok { return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid organization context"}) }
        has, err := acs.UserHasPermissionInOrg(orgID, uint(userID), permissionKey)
        if err != nil { return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()}) }
        if !has { return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"}) }
        return c.Next()
    }
}

func RequireOrgRole(acs *rbacsvc.AccessControlService, roleKey string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        userID, ok := c.Locals("userID").(int64)
        if !ok { return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "user not authenticated"}) }
        orgVal := c.Locals("orgID")
        if orgVal == nil { return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "organization context not provided"}) }
        orgID, ok := orgVal.(uint)
        if !ok { return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid organization context"}) }
        has, err := acs.UserHasRoleInOrg(orgID, uint(userID), roleKey)
        if err != nil { return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()}) }
        if !has { return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "forbidden"}) }
        return c.Next()
    }
}

