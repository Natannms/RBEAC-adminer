package middleware

import (
    "github.com/gofiber/fiber/v2"
    svc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

type RBACMiddleware struct {
    ac *svc.AccessControlService
}

func NewRBACMiddleware(ac *svc.AccessControlService) *RBACMiddleware { return &RBACMiddleware{ac: ac} }

func (m *RBACMiddleware) RequireRole(roleKey string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        uidVal := c.Locals("userID")
        if uidVal == nil { return fiber.ErrUnauthorized }
        uid := uint(uidVal.(int64))
        ok, err := m.ac.UserHasRole(uid, roleKey)
        if err != nil { return fiber.NewError(fiber.StatusInternalServerError, "rbac error") }
        if !ok { return fiber.NewError(fiber.StatusForbidden, "role required") }
        return c.Next()
    }
}

func (m *RBACMiddleware) RequirePermission(permKey string) fiber.Handler {
    return func(c *fiber.Ctx) error {
        uidVal := c.Locals("userID")
        if uidVal == nil { return fiber.ErrUnauthorized }
        uid := uint(uidVal.(int64))
        ok, err := m.ac.UserHasPermission(uid, permKey)
        if err != nil { return fiber.NewError(fiber.StatusInternalServerError, "rbac error") }
        if !ok { return fiber.NewError(fiber.StatusForbidden, "permission required") }
        return c.Next()
    }
}

