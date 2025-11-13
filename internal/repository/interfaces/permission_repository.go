package interfaces

import (
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type PermissionRepository interface {
    Create(p *domain.Permission) error
    ListAll() ([]domain.Permission, error)
    FindByKey(key string) (*domain.Permission, error)
}
