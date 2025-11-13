package rbac

import (
    "errors"
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
    "gorm.io/gorm"
)

type RoleRepo struct {
    db *gorm.DB
}

func NewRoleRepo(db *gorm.DB) repo.RoleRepository {
    return &RoleRepo{db: db}
}

func (r *RoleRepo) Create(name, key string) (*models.Role, error) {
    role := &models.Role{Name: name, Key: key}
    if err := r.db.Create(role).Error; err != nil {
        return nil, err
    }
    return role, nil
}

func (r *RoleRepo) GetByKey(key string) (*models.Role, error) {
    var role models.Role
    err := r.db.Where("key = ?", key).First(&role).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    return &role, err
}

func (r *RoleRepo) List() ([]models.Role, error) {
    var list []models.Role
    err := r.db.Find(&list).Error
    return list, err
}

func (r *RoleRepo) AssignPermission(roleID, permID uint) error {
    rp := &models.RolePermission{RoleID: roleID, PermissionID: permID}
    return r.db.FirstOrCreate(rp, rp).Error
}

func (r *RoleRepo) GetPermissions(roleID uint) ([]models.Permission, error) {
    var perms []models.Permission
    err := r.db.Table("permissions").
        Joins("JOIN role_permissions rp ON rp.permission_id = permissions.id").
        Where("rp.role_id = ?", roleID).
        Find(&perms).Error
    return perms, err
}

