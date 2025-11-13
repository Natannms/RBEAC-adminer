package rbac

import (
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
    "gorm.io/gorm"
)

type GrantRepo struct {
    db *gorm.DB
}

func NewGrantRepo(db *gorm.DB) repo.GrantRepository {
    return &GrantRepo{db: db}
}

func (g *GrantRepo) GrantRoleToUser(userID, roleID uint) error {
    ur := &models.UserRole{UserID: userID, RoleID: roleID}
    return g.db.FirstOrCreate(ur, ur).Error
}

func (g *GrantRepo) RevokeRoleFromUser(userID, roleID uint) error {
    return g.db.Where("user_id = ? AND role_id = ?", userID, roleID).Delete(&models.UserRole{}).Error
}

func (g *GrantRepo) GetUserRoles(userID uint) ([]models.Role, error) {
    var roles []models.Role
    err := g.db.Table("roles").
        Joins("JOIN user_roles ur ON ur.role_id = roles.id").
        Where("ur.user_id = ?", userID).
        Find(&roles).Error
    return roles, err
}

func (g *GrantRepo) GrantPermissionToUser(userID, permID uint) error {
    up := &models.UserPermission{UserID: userID, PermissionID: permID}
    return g.db.FirstOrCreate(up, up).Error
}

func (g *GrantRepo) RevokePermissionFromUser(userID, permID uint) error {
    return g.db.Where("user_id = ? AND permission_id = ?", userID, permID).Delete(&models.UserPermission{}).Error
}

func (g *GrantRepo) GetUserPermissions(userID uint) ([]models.Permission, error) {
    var perms []models.Permission
    err := g.db.Table("permissions").
        Joins("JOIN user_permissions up ON up.permission_id = permissions.id").
        Where("up.user_id = ?", userID).
        Find(&perms).Error
    return perms, err
}

