package rbac

import "github.com/valeai/multitenant-auth-service/internal/models"

type PermissionRepository interface {
    Create(name, key string) (*models.Permission, error)
    GetByKey(key string) (*models.Permission, error)
    List() ([]models.Permission, error)
}

type RoleRepository interface {
    Create(name, key string) (*models.Role, error)
    GetByKey(key string) (*models.Role, error)
    List() ([]models.Role, error)
    AssignPermission(roleID, permID uint) error
    GetPermissions(roleID uint) ([]models.Permission, error)
}

type GrantRepository interface {
    GrantRoleToUser(userID, roleID uint) error
    RevokeRoleFromUser(userID, roleID uint) error
    GetUserRoles(userID uint) ([]models.Role, error)

    GrantPermissionToUser(userID, permID uint) error
    RevokePermissionFromUser(userID, permID uint) error
    GetUserPermissions(userID uint) ([]models.Permission, error)
}

