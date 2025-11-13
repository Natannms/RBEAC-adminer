package rbac

import (
    "strings"

    "github.com/gofiber/fiber/v2"
)

func GetAuthContext(c *fiber.Ctx) (*AuthContext, bool) {
    ctx := c.Locals(ContextKey)
    if ctx == nil {
        return nil, false
    }
    authCtx, ok := ctx.(*AuthContext)
    return authCtx, ok
}

func SetAuthContext(c *fiber.Ctx, a *AuthContext) {
    c.Locals(ContextKey, a)
}

func ExtractOrgIDFromHeader(c *fiber.Ctx) string {
    org := c.Get("X-Organization-ID")
    if strings.TrimSpace(org) == "" {
        org = c.Get("X-Tenant-ID")
    }
    return strings.TrimSpace(org)
}
