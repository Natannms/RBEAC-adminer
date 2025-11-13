package role

import (
    "errors"
    "strings"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"

    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

var (
    ErrRoleNameRequired = errors.New("role name is required")
)

type RoleServiceImpl struct {
    roleRepo repo.RoleRepository
}

func NewRoleService(roleRepo repo.RoleRepository) RoleService {
    return &RoleServiceImpl{
        roleRepo: roleRepo,
    }
}

func (s *RoleServiceImpl) CreateRole(name, description string, organizationID *uuid.UUID) (*domain.Role, error) {
    if strings.TrimSpace(name) == "" {
        return nil, ErrRoleNameRequired
    }

    role := &domain.Role{
        ID:             uuid.New(),
        Name:           name,
        Description:    description,
        OrganizationID: organizationID,
    }

    if err := s.roleRepo.Create(role); err != nil {
        return nil, err
    }

    return role, nil
}

func (s *RoleServiceImpl) GetRoleByID(id uuid.UUID) (*domain.Role, error) {
    return s.roleRepo.FindByID(id)
}

func (s *RoleServiceImpl) ListRolesByOrganization(orgID uuid.UUID) ([]domain.Role, error) {
    return s.roleRepo.ListByOrganization(orgID)
}
