package seeds

import (
    "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type RolePermissionSeeder struct {
    RoleRepo       interfaces.RoleRepository
    PermissionRepo interfaces.PermissionRepository
}

func NewRolePermissionSeeder(roleRepo interfaces.RoleRepository, permRepo interfaces.PermissionRepository) *RolePermissionSeeder {
    return &RolePermissionSeeder{RoleRepo: roleRepo, PermissionRepo: permRepo}
}

func (s *RolePermissionSeeder) Run() error {
    return nil
}

