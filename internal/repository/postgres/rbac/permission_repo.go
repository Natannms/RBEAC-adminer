package rbac

import (
    "errors"
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
    "gorm.io/gorm"
)

type PermissionRepo struct {
    db *gorm.DB
}

func NewPermissionRepo(db *gorm.DB) repo.PermissionRepository {
    return &PermissionRepo{db: db}
}

func (r *PermissionRepo) Create(name, key string) (*models.Permission, error) {
    p := &models.Permission{Name: name, Key: key}
    if err := r.db.Create(p).Error; err != nil {
        return nil, err
    }
    return p, nil
}

func (r *PermissionRepo) GetByKey(key string) (*models.Permission, error) {
    var p models.Permission
    err := r.db.Where("key = ?", key).First(&p).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    return &p, err
}

func (r *PermissionRepo) List() ([]models.Permission, error) {
    var list []models.Permission
    err := r.db.Find(&list).Error
    return list, err
}

