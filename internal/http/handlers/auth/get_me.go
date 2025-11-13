package auth

import "github.com/gofiber/fiber/v2"

// GetMe godoc
// @Summary      Get authenticated user info
// @Description  Returns user data based on JWT authentication
// @Tags         Auth
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} map[string]interface{} "Invalid or missing token"
// @Router       /auth/me [get]
func (h *AuthHandler) GetMe(c *fiber.Ctx) error {
    userID := c.Locals("userID").(int64)
    user, err := h.service.GetMe(userID)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"user": user})
}
