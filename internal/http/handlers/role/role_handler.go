package role

import (
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/http/middleware/rbac"
    svc "github.com/valeai/multitenant-auth-service/internal/service/role"
)

type RoleHandler struct {
    roleService svc.RoleService
}

func NewRoleHandler(s svc.RoleService) *RoleHandler {
    return &RoleHandler{roleService: s}
}

type createRoleRequest struct {
    Name        string `json:"name"`
    Description string `json:"description"`
}

func (h *RoleHandler) CreateRole(c *fiber.Ctx) error {
    // CreateRole godoc
    // @Summary      Create role in organization
    // @Tags         Roles
    // @Accept       json
    // @Produce      json
    // @Param        request body createRoleRequest true "Role Data"
    // @Success      200 {object} map[string]interface{}
    // @Failure      400 {object} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Router       /roles [post]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.OrganizationID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "organization not loaded")
    }

    var req createRoleRequest
    if err := c.BodyParser(&req); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
    }
    if req.Name == "" {
        return fiber.NewError(fiber.StatusBadRequest, "role name is required")
    }

    orgUUID, err := uuid.Parse(authCtx.OrganizationID)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid organization id")
    }

    r, err := h.roleService.CreateRole(req.Name, req.Description, &orgUUID)
    if err != nil || r == nil {
        return fiber.NewError(fiber.StatusBadRequest, "failed to create role")
    }

    return c.JSON(fiber.Map{
        "id":            r.ID,
        "organizationId": r.OrganizationID,
        "name":          r.Name,
        "description":   r.Description,
        "createdAt":     r.CreatedAt,
    })
}

func (h *RoleHandler) ListRoles(c *fiber.Ctx) error {
    // ListRoles godoc
    // @Summary      List roles in organization
    // @Tags         Roles
    // @Produce      json
    // @Success      200 {array} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Router       /roles [get]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.OrganizationID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "organization not loaded")
    }

    orgUUID, err := uuid.Parse(authCtx.OrganizationID)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid organization id")
    }

    roles, err := h.roleService.ListRolesByOrganization(orgUUID)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }

    resp := []fiber.Map{}
    for _, r := range roles {
        resp = append(resp, fiber.Map{
            "id":            r.ID,
            "organizationId": r.OrganizationID,
            "name":          r.Name,
            "description":   r.Description,
            "createdAt":     r.CreatedAt,
        })
    }
    return c.JSON(resp)
}
