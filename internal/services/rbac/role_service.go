package rbac

import (
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
)

type RoleService struct {
    repo repo.RoleRepository
}

func NewRoleService(r repo.RoleRepository) *RoleService { return &RoleService{repo: r} }

func (s *RoleService) CreateRole(name, key string) (*models.Role, error) { return s.repo.Create(name, key) }
func (s *RoleService) ListRoles() ([]models.Role, error) { return s.repo.List() }
func (s *RoleService) AssignPermission(roleID, permID uint) error { return s.repo.AssignPermission(roleID, permID) }
func (s *RoleService) GetRolePermissions(roleID uint) ([]models.Permission, error) { return s.repo.GetPermissions(roleID) }
func (s *RoleService) GetRoleByKey(key string) (*models.Role, error) { return s.repo.GetByKey(key) }
