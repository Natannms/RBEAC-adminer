package interfaces

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type RoleRepository interface {
    Create(role *domain.Role) error
    FindByID(id uuid.UUID) (*domain.Role, error)
    ListByOrganization(orgID uuid.UUID) ([]domain.Role, error)
}

