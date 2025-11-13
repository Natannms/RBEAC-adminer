package permission

import (
    "github.com/gofiber/fiber/v2"

    svc "github.com/valeai/multitenant-auth-service/internal/service/permission"
)

type PermissionHandler struct {
    permissionService svc.PermissionService
}

func NewPermissionHandler(s svc.PermissionService) *PermissionHandler {
    return &PermissionHandler{permissionService: s}
}

type createPermissionRequest struct {
    Key         string `json:"key"`
    Description string `json:"description"`
}

func (h *PermissionHandler) CreatePermission(c *fiber.Ctx) error {
    // CreatePermission godoc
    // @Summary      Create a global permission
    // @Tags         Permissions
    // @Accept       json
    // @Produce      json
    // @Param        request body createPermissionRequest true "Permission Data"
    // @Success      200 {object} map[string]interface{}
    // @Failure      400 {object} map[string]interface{}
    // @Router       /permissions [post]
    var req createPermissionRequest
    if err := c.BodyParser(&req); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
    }
    if req.Key == "" {
        return fiber.NewError(fiber.StatusBadRequest, "permission key is required")
    }

    p, err := h.permissionService.CreatePermission(req.Key, req.Description)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }

    return c.JSON(fiber.Map{
        "id":          p.ID,
        "key":         p.Key,
        "description": p.Description,
        "createdAt":   p.CreatedAt,
    })
}

func (h *PermissionHandler) ListPermissions(c *fiber.Ctx) error {
    // ListPermissions godoc
    // @Summary      List all permissions
    // @Tags         Permissions
    // @Produce      json
    // @Success      200 {array} map[string]interface{}
    // @Router       /permissions [get]
    perms, err := h.permissionService.ListPermissions()
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }

    resp := []fiber.Map{}
    for _, p := range perms {
        resp = append(resp, fiber.Map{
            "id":          p.ID,
            "key":         p.Key,
            "description": p.Description,
            "createdAt":   p.CreatedAt,
        })
    }
    return c.JSON(resp)
}
