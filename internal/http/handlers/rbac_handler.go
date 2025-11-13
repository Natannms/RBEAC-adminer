package handlers

import (
    "github.com/gofiber/fiber/v2"
    "strconv"
    permSvc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

type RBACHandlers struct {
    perms *permSvc.PermissionService
    roles *permSvc.RoleService
    ac    *permSvc.AccessControlService
}

func NewRBACHandlers(p *permSvc.PermissionService, r *permSvc.RoleService, ac *permSvc.AccessControlService) *RBACHandlers {
    return &RBACHandlers{perms: p, roles: r, ac: ac}
}

type createPermReq struct{ Name string `json:"name"`; Key string `json:"key"` }
func (h *RBACHandlers) CreatePermission(c *fiber.Ctx) error {
    var req createPermReq
    if err := c.BodyParser(&req); err != nil { return fiber.NewError(fiber.StatusBadRequest, "invalid body") }
    p, err := h.perms.CreatePermission(req.Name, req.Key)
    if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(p)
}
func (h *RBACHandlers) ListPermissions(c *fiber.Ctx) error {
    list, err := h.perms.ListPermissions(); if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(list)
}

type createRoleReq struct{ Name string `json:"name"`; Key string `json:"key"` }
func (h *RBACHandlers) CreateRole(c *fiber.Ctx) error {
    var req createRoleReq
    if err := c.BodyParser(&req); err != nil { return fiber.NewError(fiber.StatusBadRequest, "invalid body") }
    r, err := h.roles.CreateRole(req.Name, req.Key)
    if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(r)
}
func (h *RBACHandlers) ListRoles(c *fiber.Ctx) error {
    list, err := h.roles.ListRoles(); if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(list)
}

func (h *RBACHandlers) AssignPermissionToRole(c *fiber.Ctx) error {
    roleKey := c.Params("roleKey")
    permKey := c.Params("permKey")
    role, err := h.roles.GetRoleByKey(roleKey)
    if err != nil || role == nil { return fiber.NewError(fiber.StatusNotFound, "role not found") }
    perm, err := h.perms.GetPermissionByKey(permKey)
    if err != nil || perm == nil { return fiber.NewError(fiber.StatusNotFound, "permission not found") }
    if err := h.roles.AssignPermission(role.ID, perm.ID); err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(fiber.Map{"assigned": true})
}

func (h *RBACHandlers) GrantRoleToUser(c *fiber.Ctx) error {
    uidStr := c.Params("userID")
    roleKey := c.Params("roleKey")
    uid64, err := strconv.ParseUint(uidStr, 10, 64); if err != nil { return fiber.NewError(fiber.StatusBadRequest, "invalid userID") }
    role, err := h.roles.GetRoleByKey(roleKey); if err != nil || role == nil { return fiber.NewError(fiber.StatusNotFound, "role not found") }
    if err := h.ac.GrantRoleToUser(uint(uid64), role.ID); err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(fiber.Map{"granted": true})
}

func (h *RBACHandlers) RevokeRoleFromUser(c *fiber.Ctx) error {
    uidStr := c.Params("userID")
    roleKey := c.Params("roleKey")
    uid64, err := strconv.ParseUint(uidStr, 10, 64); if err != nil { return fiber.NewError(fiber.StatusBadRequest, "invalid userID") }
    role, err := h.roles.GetRoleByKey(roleKey); if err != nil || role == nil { return fiber.NewError(fiber.StatusNotFound, "role not found") }
    if err := h.ac.RevokeRoleFromUser(uint(uid64), role.ID); err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(fiber.Map{"revoked": true})
}

func (h *RBACHandlers) GrantPermissionToUser(c *fiber.Ctx) error {
    uidStr := c.Params("userID")
    permKey := c.Params("permKey")
    uid64, err := strconv.ParseUint(uidStr, 10, 64); if err != nil { return fiber.NewError(fiber.StatusBadRequest, "invalid userID") }
    perm, err := h.perms.GetPermissionByKey(permKey); if err != nil || perm == nil { return fiber.NewError(fiber.StatusNotFound, "permission not found") }
    if err := h.ac.GrantPermissionToUser(uint(uid64), perm.ID); err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(fiber.Map{"granted": true})
}

func (h *RBACHandlers) RevokePermissionFromUser(c *fiber.Ctx) error {
    uidStr := c.Params("userID")
    permKey := c.Params("permKey")
    uid64, err := strconv.ParseUint(uidStr, 10, 64); if err != nil { return fiber.NewError(fiber.StatusBadRequest, "invalid userID") }
    perm, err := h.perms.GetPermissionByKey(permKey); if err != nil || perm == nil { return fiber.NewError(fiber.StatusNotFound, "permission not found") }
    if err := h.ac.RevokePermissionFromUser(uint(uid64), perm.ID); err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(fiber.Map{"revoked": true})
}

func (h *RBACHandlers) GetResolvedUserPermissions(c *fiber.Ctx) error {
    uidStr := c.Params("userID")
    uid64, err := strconv.ParseUint(uidStr, 10, 64); if err != nil { return fiber.NewError(fiber.StatusBadRequest, "invalid userID") }
    perms, err := h.ac.ResolveFinalUserPermissions(uint(uid64)); if err != nil { return fiber.NewError(fiber.StatusBadRequest, err.Error()) }
    return c.JSON(perms)
}
