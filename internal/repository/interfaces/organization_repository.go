package interfaces

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type OrganizationRepository interface {
    Create(org *domain.Organization) error
    Update(org *domain.Organization) error
    FindByID(id uuid.UUID) (*domain.Organization, error)
    FindBySlug(slug string) (*domain.Organization, error)
    ListAll() ([]domain.Organization, error)
    ListByUser(userID uuid.UUID) ([]domain.Organization, error)
}
