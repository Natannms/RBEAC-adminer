package middleware

import (
    "strconv"
    "github.com/gofiber/fiber/v2"
)

func TenantContext() fiber.Handler {
    return func(c *fiber.Ctx) error {
        orgHeader := c.Get("X-Org-ID")
        if orgHeader != "" {
            if orgID, err := strconv.ParseUint(orgHeader, 10, 64); err == nil {
                c.Locals("orgID", uint(orgID))
            }
        }
        if c.Locals("orgID") == nil {
            orgQuery := c.Query("orgId")
            if orgQuery != "" {
                if orgID, err := strconv.ParseUint(orgQuery, 10, 64); err == nil {
                    c.Locals("orgID", uint(orgID))
                }
            }
        }
        return c.Next()
    }
}

