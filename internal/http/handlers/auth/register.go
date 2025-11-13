package auth

import "github.com/gofiber/fiber/v2"

type RegisterRequest struct {
    Name     string `json:"name"`
    Email    string `json:"email"`
    Password string `json:"password"`
}

// Register godoc
// @Summary      Register a new user
// @Description  Creates a new user account with email, password and name
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body RegisterRequest true "Register Data"
// @Success      201 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{} "Invalid request or email already registered"
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
    var req RegisterRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
    }
    user, err := h.service.Register(req.Name, req.Email, req.Password)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }
    return c.Status(fiber.StatusCreated).JSON(fiber.Map{"user": user})
}
