package permission

import (
    "errors"

    "gorm.io/gorm"

    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type PostgresPermissionAdapter struct {
    DB *gorm.DB
}

func NewPostgresPermissionAdapter(db *gorm.DB) repo.PermissionRepository {
    return &PostgresPermissionAdapter{DB: db}
}

func (a *PostgresPermissionAdapter) Create(p *domain.Permission) error {
    return a.DB.Create(p).Error
}

func (a *PostgresPermissionAdapter) ListAll() ([]domain.Permission, error) {
    var perms []domain.Permission
    err := a.DB.Find(&perms).Error

    if err != nil {
        return nil, err
    }
    return perms, nil
}

func (a *PostgresPermissionAdapter) FindByKey(key string) (*domain.Permission, error) {
    var perm domain.Permission

    err := a.DB.Where("key = ?", key).First(&perm).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &perm, nil
}
