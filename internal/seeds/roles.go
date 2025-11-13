package seeds

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type RoleSeeder struct {
    RoleRepo interfaces.RoleRepository
}

func NewRoleSeeder(repo interfaces.RoleRepository) *RoleSeeder {
    return &RoleSeeder{RoleRepo: repo}
}

func (s *RoleSeeder) Run() error {
    names := []string{"owner", "admin", "manager", "member", "viewer"}
    for _, n := range names {
        r := &domain.Role{
            ID:             uuid.New(),
            OrganizationID: nil,
            Name:           n,
            Description:    n,
        }
        if err := s.RoleRepo.Create(r); err != nil {
            return err
        }
    }
    return nil
}

