package routes

import (
    "github.com/gofiber/fiber/v2"
    h "github.com/valeai/multitenant-auth-service/internal/http/handlers"
    mw "github.com/valeai/multitenant-auth-service/internal/http/middleware"
    rbacsvc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

func RegisterAdminRBACRoutes(group fiber.Router, hnd *h.AdminRBACHandler, acs *rbacsvc.AccessControlService) {
    r := group.Group("/admin/rbac")

    rbac := mw.NewRBACMiddleware(acs)

    r.Post("/permissions", rbac.RequireRole("owner"), hnd.CreatePermission)
    r.Get("/permissions", rbac.RequireRole("owner"), hnd.ListPermissions)

    r.Post("/roles", rbac.RequireRole("owner"), hnd.CreateRole)
    r.Get("/roles", rbac.RequireRole("owner"), hnd.ListRoles)
    r.Post("/roles/:roleKey/assign/:permKey", rbac.RequireRole("owner"), hnd.AssignPermissionToRole)

    r.Post("/org/:orgID/user/:userID/role/:roleKey/grant", mw.RequireOrgRole(acs, "admin"), hnd.GrantRoleToUserOrg)
    r.Post("/org/:orgID/user/:userID/role/:roleKey/revoke", mw.RequireOrgRole(acs, "admin"), hnd.RevokeRoleFromUserOrg)

    r.Post("/org/:orgID/user/:userID/permission/:permKey/grant", mw.RequireOrgRole(acs, "admin"), hnd.GrantPermissionToUserOrg)
    r.Post("/org/:orgID/user/:userID/permission/:permKey/revoke", mw.RequireOrgRole(acs, "admin"), hnd.RevokePermissionFromUserOrg)

    r.Get("/org/:orgID/user/:userID/permissions", mw.RequireOrgRole(acs, "admin"), hnd.ListUserPermissionsInOrg)
}

