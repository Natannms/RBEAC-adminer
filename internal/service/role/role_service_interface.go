package role

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type RoleService interface {
    CreateRole(name, description string, organizationID *uuid.UUID) (*domain.Role, error)
    GetRoleByID(id uuid.UUID) (*domain.Role, error)
    ListRolesByOrganization(orgID uuid.UUID) ([]domain.Role, error)
}

