package rbac

import (
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
)

type PermissionService struct {
    repo repo.PermissionRepository
}

func NewPermissionService(r repo.PermissionRepository) *PermissionService { return &PermissionService{repo: r} }

func (s *PermissionService) CreatePermission(name, key string) (*models.Permission, error) { return s.repo.Create(name, key) }
func (s *PermissionService) ListPermissions() ([]models.Permission, error) { return s.repo.List() }
func (s *PermissionService) GetPermissionByKey(key string) (*models.Permission, error) { return s.repo.GetByKey(key) }

