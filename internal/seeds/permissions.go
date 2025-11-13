package seeds

import (
    "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type PermissionSeeder struct {
    PermissionRepo interfaces.PermissionRepository
}

func NewPermissionSeeder(repo interfaces.PermissionRepository) *PermissionSeeder {
    return &PermissionSeeder{PermissionRepo: repo}
}

func (s *PermissionSeeder) Run() error {
    keys := []string{
        "user.create",
        "user.update",
        "user.delete",
        "user.view",
        "organization.create",
        "organization.update",
        "organization.delete",
        "role.create",
        "role.update",
        "role.delete",
        "role.view",
        "permission.view",
    }
    for _, k := range keys {
        existing, err := s.PermissionRepo.FindByKey(k)
        if err != nil {
            return err
        }
        if existing == nil {
            p := &domain.Permission{Key: k, Description: k}
            if err := s.PermissionRepo.Create(p); err != nil {
                return err
            }
        }
    }
    return nil
}

