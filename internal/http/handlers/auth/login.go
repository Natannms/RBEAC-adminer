package auth

import "github.com/gofiber/fiber/v2"

type LoginRequest struct {
    Email    string `json:"email"`
    Password string `json:"password"`
}

// Login godoc
// @Summary      Login into the system
// @Description  Returns a JWT token for the authenticated user
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body LoginRequest true "Login Data"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{} "Missing or malformed request"
// @Failure      401 {object} map[string]interface{} "Invalid credentials"
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
    var req LoginRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
    }
    token, user, err := h.service.Login(req.Email, req.Password)
    if err != nil {
        return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
    }
    return c.JSON(fiber.Map{"user": user, "token": token})
}
