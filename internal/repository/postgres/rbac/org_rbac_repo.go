package rbac

import (
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
    "gorm.io/gorm"
)

type PostgresOrgRBACRepository struct {
    db *gorm.DB
}

func NewPostgresOrgRBACRepository(db *gorm.DB) repo.OrgRBACRepository { return &PostgresOrgRBACRepository{db: db} }

func (r *PostgresOrgRBACRepository) GrantRoleToUser(orgID, userID, roleID uint) error {
    rec := &models.OrganizationUserRole{OrganizationID: orgID, UserID: userID, RoleID: roleID}
    return r.db.Create(rec).Error
}

func (r *PostgresOrgRBACRepository) RevokeRoleFromUser(orgID, userID, roleID uint) error {
    return r.db.Where("organization_id = ? AND user_id = ? AND role_id = ?", orgID, userID, roleID).Delete(&models.OrganizationUserRole{}).Error
}

func (r *PostgresOrgRBACRepository) GetUserRolesInOrg(orgID, userID uint) ([]models.Role, error) {
    var roles []models.Role
    err := r.db.Table("roles").
        Joins("JOIN organization_user_roles our ON our.role_id = roles.id").
        Where("our.organization_id = ? AND our.user_id = ?", orgID, userID).
        Find(&roles).Error
    return roles, err
}

func (r *PostgresOrgRBACRepository) GrantPermissionToUser(orgID, userID, permID uint) error {
    rec := &models.OrganizationUserPermission{OrganizationID: orgID, UserID: userID, PermissionID: permID}
    return r.db.Create(rec).Error
}

func (r *PostgresOrgRBACRepository) RevokePermissionFromUser(orgID, userID, permID uint) error {
    return r.db.Where("organization_id = ? AND user_id = ? AND permission_id = ?", orgID, userID, permID).Delete(&models.OrganizationUserPermission{}).Error
}

func (r *PostgresOrgRBACRepository) GetUserPermissionsInOrg(orgID, userID uint) ([]models.Permission, error) {
    var perms []models.Permission
    err := r.db.Table("permissions").
        Joins("JOIN organization_user_permissions oup ON oup.permission_id = permissions.id").
        Where("oup.organization_id = ? AND oup.user_id = ?", orgID, userID).
        Find(&perms).Error
    return perms, err
}

