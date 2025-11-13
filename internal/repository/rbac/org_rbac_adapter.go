package rbac

import "github.com/valeai/multitenant-auth-service/internal/models"

type OrgRBACRepository interface {
    GrantRoleToUser(orgID, userID, roleID uint) error
    RevokeRoleFromUser(orgID, userID, roleID uint) error
    GetUserRolesInOrg(orgID, userID uint) ([]models.Role, error)

    GrantPermissionToUser(orgID, userID, permID uint) error
    RevokePermissionFromUser(orgID, userID, permID uint) error
    GetUserPermissionsInOrg(orgID, userID uint) ([]models.Permission, error)
}

