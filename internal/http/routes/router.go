package routes

import (
    "github.com/gofiber/fiber/v2"

    authmw "github.com/valeai/multitenant-auth-service/internal/http/middleware"
    "github.com/valeai/multitenant-auth-service/internal/http/middleware/rbac"

    userHandler "github.com/valeai/multitenant-auth-service/internal/http/handlers/user"
    orgHandler "github.com/valeai/multitenant-auth-service/internal/http/handlers/organization"
    memberHandler "github.com/valeai/multitenant-auth-service/internal/http/handlers/membership"
    roleHandler "github.com/valeai/multitenant-auth-service/internal/http/handlers/role"
    permHandler "github.com/valeai/multitenant-auth-service/internal/http/handlers/permission"
)

type RouterConfig struct {
    App *fiber.App

    ClerkAuthMiddleware     *authmw.ClerkAuthMiddleware
    LoadOrgMiddleware       *rbac.LoadOrganizationMiddleware

    UserHandler        *userHandler.UserHandler
    OrganizationHandler *orgHandler.OrganizationHandler
    MembershipHandler  *memberHandler.MembershipHandler
    RoleHandler        *roleHandler.RoleHandler
    PermissionHandler  *permHandler.PermissionHandler
}

func Register(config RouterConfig) {
    config.App.Get("/health", func(c *fiber.Ctx) error {
        return c.JSON(fiber.Map{"status": "ok"})
    })

    auth := config.App.Group("/auth")
    auth.Get("/me",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.LoadOrgMiddleware.LoadCurrentOrganization(),
        config.UserHandler.GetMe,
    )

    users := config.App.Group("/users")
    users.Get("/:id",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.LoadOrgMiddleware.LoadCurrentOrganization(),
        rbac.RequirePermission("user.read"),
        config.UserHandler.GetUserByID,
    )

    org := config.App.Group("/organizations")
    org.Post("/",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.OrganizationHandler.CreateOrganization,
    )
    org.Put("/:id",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.LoadOrgMiddleware.LoadCurrentOrganization(),
        rbac.RequirePermission("org.update"),
        config.OrganizationHandler.UpdateOrganization,
    )
    org.Get("/:id",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.LoadOrgMiddleware.LoadCurrentOrganization(),
        rbac.RequirePermission("org.read"),
        config.OrganizationHandler.GetOrganizationByID,
    )
    org.Get("/",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        rbac.RequireRole("admin"),
        config.OrganizationHandler.ListAllOrganizations,
    )
    org.Get("/mine",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.OrganizationHandler.ListUserOrganizations,
    )

    members := config.App.Group("/memberships")
    members.Post("/",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.LoadOrgMiddleware.LoadCurrentOrganization(),
        rbac.RequirePermission("membership.invite"),
        config.MembershipHandler.InviteMember,
    )
    members.Get("/",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.LoadOrgMiddleware.LoadCurrentOrganization(),
        rbac.RequirePermission("membership.read"),
        config.MembershipHandler.ListMembers,
    )

    roles := config.App.Group("/roles")
    roles.Post("/",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.LoadOrgMiddleware.LoadCurrentOrganization(),
        rbac.RequirePermission("role.create"),
        config.RoleHandler.CreateRole,
    )
    roles.Get("/",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        config.LoadOrgMiddleware.LoadCurrentOrganization(),
        rbac.RequirePermission("role.read"),
        config.RoleHandler.ListRoles,
    )

    perms := config.App.Group("/permissions")
    perms.Post("/",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        rbac.RequireRole("owner"),
        config.PermissionHandler.CreatePermission,
    )
    perms.Get("/",
        config.ClerkAuthMiddleware.RequireAuthenticatedUser(),
        rbac.RequirePermission("permission.read"),
        config.PermissionHandler.ListPermissions,
    )
}
