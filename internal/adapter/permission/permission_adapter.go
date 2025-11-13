package permission

import (
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type PermissionAdapter struct {
    Conn any
}

func NewPermissionAdapter(conn any) repo.PermissionRepository {
    return &PermissionAdapter{Conn: conn}
}

func (a *PermissionAdapter) Create(p *domain.Permission) error { panic("not implemented") }
func (a *PermissionAdapter) ListAll() ([]domain.Permission, error) { panic("not implemented") }
func (a *PermissionAdapter) FindByKey(key string) (*domain.Permission, error) { panic("not implemented") }

