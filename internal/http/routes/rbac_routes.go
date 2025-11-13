package routes

import (
    "github.com/gofiber/fiber/v2"
    h "github.com/valeai/multitenant-auth-service/internal/http/handlers"
)

func SetupRBACRoutes(app *fiber.App, handlers *h.RBACHandlers) {
    g := app.Group("/v1/rbac")
    g.Post("/permissions", handlers.CreatePermission)
    g.Get("/permissions", handlers.ListPermissions)
    g.Post("/roles", handlers.CreateRole)
    g.Get("/roles", handlers.ListRoles)
    g.Post("/roles/:roleKey/permission/:permKey", handlers.AssignPermissionToRole)
    g.Post("/user/:userID/role/:roleKey/grant", handlers.GrantRoleToUser)
    g.Post("/user/:userID/role/:roleKey/revoke", handlers.RevokeRoleFromUser)
    g.Post("/user/:userID/permission/:permKey/grant", handlers.GrantPermissionToUser)
    g.Post("/user/:userID/permission/:permKey/revoke", handlers.RevokePermissionFromUser)
    g.Get("/user/:userID/permissions", handlers.GetResolvedUserPermissions)
}

