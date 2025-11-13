package handlers

import (
    "strconv"
    "github.com/gofiber/fiber/v2"
    "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

type AdminRBACHandler struct {
    roleService   *rbac.RoleService
    permService   *rbac.PermissionService
    accessControl *rbac.AccessControlService
}

func NewAdminRBACHandler(roleSvc *rbac.RoleService, permSvc *rbac.PermissionService, acs *rbac.AccessControlService) *AdminRBACHandler {
    return &AdminRBACHandler{roleService: roleSvc, permService: permSvc, accessControl: acs}
}

type CreatePermissionRequest struct {
    Name string `json:"name" example:"User Read"`
    Key  string `json:"key" example:"user.read"`
}

type CreateRoleRequest struct {
    Name string `json:"name" example:"Admin"`
    Key  string `json:"key" example:"admin"`
}

// CreatePermission godoc
// @Summary      Create a global permission
// @Tags         Admin RBAC
// @Accept       json
// @Produce      json
// @Param        request body handlers.CreatePermissionRequest true "Permission Data"
// @Success      200 {object} models.Permission
// @Router       /admin/rbac/permissions [post]
func (h *AdminRBACHandler) CreatePermission(c *fiber.Ctx) error {
    var body CreatePermissionRequest
    if err := c.BodyParser(&body); err != nil { return fiber.ErrBadRequest }
    perm, err := h.permService.CreatePermission(body.Name, body.Key)
    if err != nil { return fiber.NewError(fiber.StatusInternalServerError, err.Error()) }
    return c.JSON(perm)
}

// ListPermissions godoc
// @Summary      List all global permissions
// @Tags         Admin RBAC
// @Produce      json
// @Success      200 {array} models.Permission
// @Router       /admin/rbac/permissions [get]
func (h *AdminRBACHandler) ListPermissions(c *fiber.Ctx) error {
    perms, err := h.permService.ListPermissions()
    if err != nil { return fiber.ErrInternalServerError }
    return c.JSON(perms)
}

// CreateRole godoc
// @Summary      Create a global role
// @Tags         Admin RBAC
// @Accept       json
// @Produce      json
// @Param        request body handlers.CreateRoleRequest true "Role Data"
// @Success      200 {object} models.Role
// @Router       /admin/rbac/roles [post]
func (h *AdminRBACHandler) CreateRole(c *fiber.Ctx) error {
    var body CreateRoleRequest
    if err := c.BodyParser(&body); err != nil { return fiber.ErrBadRequest }
    role, err := h.roleService.CreateRole(body.Name, body.Key)
    if err != nil { return fiber.NewError(fiber.StatusInternalServerError, err.Error()) }
    return c.JSON(role)
}

// ListRoles godoc
// @Summary      List all global roles
// @Tags         Admin RBAC
// @Produce      json
// @Success      200 {array} models.Role
// @Router       /admin/rbac/roles [get]
func (h *AdminRBACHandler) ListRoles(c *fiber.Ctx) error {
    roles, err := h.roleService.ListRoles()
    if err != nil { return fiber.ErrInternalServerError }
    return c.JSON(roles)
}

// AssignPermissionToRole godoc
// @Summary      Assign permission to role
// @Tags         Admin RBAC
// @Produce      json
// @Param        roleKey path string true "Role Key"
// @Param        permKey path string true "Permission Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/roles/{roleKey}/assign/{permKey} [post]
func (h *AdminRBACHandler) AssignPermissionToRole(c *fiber.Ctx) error {
    roleKey := c.Params("roleKey")
    permKey := c.Params("permKey")
    role, err := h.roleService.GetRoleByKey(roleKey)
    if err != nil || role == nil { return fiber.ErrNotFound }
    perm, err := h.permService.GetPermissionByKey(permKey)
    if err != nil || perm == nil { return fiber.ErrNotFound }
    if err := h.roleService.AssignPermission(role.ID, perm.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "permission assigned"})
}

// GrantRoleToUser godoc
// @Summary      Grant role to user (global)
// @Tags         Admin RBAC
// @Produce      json
// @Param        userID path int true "User ID"
// @Param        roleKey path string true "Role Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/user/{userID}/role/{roleKey}/grant [post]
func (h *AdminRBACHandler) GrantRoleToUser(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    roleKey := c.Params("roleKey")
    role, err := h.roleService.GetRoleByKey(roleKey)
    if err != nil || role == nil { return fiber.ErrNotFound }
    if err := h.accessControl.GrantRoleToUser(uint(userID), role.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "role granted"})
}

// RevokeRoleFromUser godoc
// @Summary      Revoke role from user (global)
// @Tags         Admin RBAC
// @Produce      json
// @Param        userID path int true "User ID"
// @Param        roleKey path string true "Role Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/user/{userID}/role/{roleKey}/revoke [post]
func (h *AdminRBACHandler) RevokeRoleFromUser(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    roleKey := c.Params("roleKey")
    role, err := h.roleService.GetRoleByKey(roleKey)
    if err != nil || role == nil { return fiber.ErrNotFound }
    if err := h.accessControl.RevokeRoleFromUser(uint(userID), role.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "role revoked"})
}

// GrantPermissionToUser godoc
// @Summary      Grant permission to user (global)
// @Tags         Admin RBAC
// @Produce      json
// @Param        userID path int true "User ID"
// @Param        permKey path string true "Permission Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/user/{userID}/permission/{permKey}/grant [post]
func (h *AdminRBACHandler) GrantPermissionToUser(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    permKey := c.Params("permKey")
    perm, err := h.permService.GetPermissionByKey(permKey)
    if err != nil || perm == nil { return fiber.ErrNotFound }
    if err := h.accessControl.GrantPermissionToUser(uint(userID), perm.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "permission granted"})
}

// RevokePermissionFromUser godoc
// @Summary      Revoke permission from user (global)
// @Tags         Admin RBAC
// @Produce      json
// @Param        userID path int true "User ID"
// @Param        permKey path string true "Permission Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/user/{userID}/permission/{permKey}/revoke [post]
func (h *AdminRBACHandler) RevokePermissionFromUser(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    permKey := c.Params("permKey")
    perm, err := h.permService.GetPermissionByKey(permKey)
    if err != nil || perm == nil { return fiber.ErrNotFound }
    if err := h.accessControl.RevokePermissionFromUser(uint(userID), perm.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "permission revoked"})
}

// GrantRoleToUserOrg godoc
// @Summary      Grant role to user in an organization
// @Tags         Admin RBAC
// @Produce      json
// @Param        orgID path int true "Organization ID"
// @Param        userID path int true "User ID"
// @Param        roleKey path string true "Role Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/org/{orgID}/user/{userID}/role/{roleKey}/grant [post]
func (h *AdminRBACHandler) GrantRoleToUserOrg(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    orgID, _ := strconv.Atoi(c.Params("orgID"))
    roleKey := c.Params("roleKey")
    role, err := h.roleService.GetRoleByKey(roleKey)
    if err != nil || role == nil { return fiber.ErrNotFound }
    if err := h.accessControl.GrantRoleToUserOrg(uint(orgID), uint(userID), role.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "role granted"})
}

// RevokeRoleFromUserOrg godoc
// @Summary      Revoke role from user in an organization
// @Tags         Admin RBAC
// @Produce      json
// @Param        orgID path int true "Organization ID"
// @Param        userID path int true "User ID"
// @Param        roleKey path string true "Role Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/org/{orgID}/user/{userID}/role/{roleKey}/revoke [post]
func (h *AdminRBACHandler) RevokeRoleFromUserOrg(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    orgID, _ := strconv.Atoi(c.Params("orgID"))
    roleKey := c.Params("roleKey")
    role, err := h.roleService.GetRoleByKey(roleKey)
    if err != nil || role == nil { return fiber.ErrNotFound }
    if err := h.accessControl.RevokeRoleFromUserOrg(uint(orgID), uint(userID), role.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "role revoked"})
}

// GrantPermissionToUserOrg godoc
// @Summary      Grant permission to user in an organization
// @Tags         Admin RBAC
// @Produce      json
// @Param        orgID path int true "Organization ID"
// @Param        userID path int true "User ID"
// @Param        permKey path string true "Permission Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/org/{orgID}/user/{userID}/permission/{permKey}/grant [post]
func (h *AdminRBACHandler) GrantPermissionToUserOrg(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    orgID, _ := strconv.Atoi(c.Params("orgID"))
    permKey := c.Params("permKey")
    perm, err := h.permService.GetPermissionByKey(permKey)
    if err != nil || perm == nil { return fiber.ErrNotFound }
    if err := h.accessControl.GrantPermissionToUserOrg(uint(orgID), uint(userID), perm.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "permission granted"})
}

// RevokePermissionFromUserOrg godoc
// @Summary      Revoke permission from user in an organization
// @Tags         Admin RBAC
// @Produce      json
// @Param        orgID path int true "Organization ID"
// @Param        userID path int true "User ID"
// @Param        permKey path string true "Permission Key"
// @Success      200 {object} map[string]string
// @Router       /admin/rbac/org/{orgID}/user/{userID}/permission/{permKey}/revoke [post]
func (h *AdminRBACHandler) RevokePermissionFromUserOrg(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    orgID, _ := strconv.Atoi(c.Params("orgID"))
    permKey := c.Params("permKey")
    perm, err := h.permService.GetPermissionByKey(permKey)
    if err != nil || perm == nil { return fiber.ErrNotFound }
    if err := h.accessControl.RevokePermissionFromUserOrg(uint(orgID), uint(userID), perm.ID); err != nil { return fiber.ErrInternalServerError }
    return c.JSON(fiber.Map{"message": "permission revoked"})
}

// ListUserPermissionsInOrg godoc
// @Summary      List resolved permissions of user in an organization
// @Tags         Admin RBAC
// @Produce      json
// @Param        orgID path int true "Organization ID"
// @Param        userID path int true "User ID"
// @Success      200 {array} models.Permission
// @Router       /admin/rbac/org/{orgID}/user/{userID}/permissions [get]
func (h *AdminRBACHandler) ListUserPermissionsInOrg(c *fiber.Ctx) error {
    userID, _ := strconv.Atoi(c.Params("userID"))
    orgID, _ := strconv.Atoi(c.Params("orgID"))
    perms, err := h.accessControl.ResolveFinalUserPermissionsInOrg(uint(orgID), uint(userID))
    if err != nil { return fiber.ErrInternalServerError }
    return c.JSON(perms)
}
