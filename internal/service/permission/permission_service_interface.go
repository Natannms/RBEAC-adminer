package permission

import (
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type PermissionService interface {
    CreatePermission(key, description string) (*domain.Permission, error)
    ListPermissions() ([]domain.Permission, error)
    GetPermissionByKey(key string) (*domain.Permission, error)
}

