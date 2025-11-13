package user

import (
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/http/middleware/rbac"
    svc "github.com/valeai/multitenant-auth-service/internal/service/user"
)

type UserHandler struct {
    userService svc.UserService
}

func NewUserHandler(u svc.UserService) *UserHandler {
    return &UserHandler{userService: u}
}

func (h *UserHandler) GetMe(c *fiber.Ctx) error {
    // GetMe godoc
    // @Summary      Get authenticated user
    // @Description  Returns the authenticated user data
    // @Tags         Auth
    // @Accept       json
    // @Produce      json
    // @Success      200 {object} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Router       /auth/me [get]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.UserID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
    }

    uid, err := uuid.Parse(authCtx.UserID)
    if err != nil {
        return fiber.NewError(fiber.StatusUnauthorized, "invalid user id")
    }

    u, err := h.userService.GetUserByID(uid)
    if err != nil || u == nil {
        return fiber.NewError(fiber.StatusNotFound, "user not found")
    }

    return c.JSON(fiber.Map{
        "id":        u.ID,
        "name":      u.Name,
        "email":     u.Email,
        "createdAt": u.CreatedAt,
    })
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
    // GetUserByID godoc
    // @Summary      Get user by ID
    // @Tags         Users
    // @Produce      json
    // @Param        id   path      string true  "User ID"
    // @Success      200 {object} map[string]interface{}
    // @Failure      400 {object} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Failure      404 {object} map[string]interface{}
    // @Router       /users/{id} [get]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.OrganizationID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "organization not loaded")
    }

    idParam := c.Params("id")
    if idParam == "" {
        return fiber.NewError(fiber.StatusBadRequest, "missing user id")
    }
    uid, err := uuid.Parse(idParam)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid user id")
    }

    u, err := h.userService.GetUserByID(uid)
    if err != nil || u == nil {
        return fiber.NewError(fiber.StatusNotFound, "user not found")
    }

    return c.JSON(fiber.Map{
        "id":        u.ID,
        "name":      u.Name,
        "email":     u.Email,
        "createdAt": u.CreatedAt,
    })
}
