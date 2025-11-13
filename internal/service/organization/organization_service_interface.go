package organization

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type OrganizationService interface {
    CreateOrganization(ownerID uuid.UUID, name string) (*domain.Organization, error)
    UpdateOrganization(id uuid.UUID, name string) (*domain.Organization, error)
    GetOrganizationByID(id uuid.UUID) (*domain.Organization, error)
    GetOrganizationBySlug(slug string) (*domain.Organization, error)
    ListAllOrganizations() ([]domain.Organization, error)
    ListOrganizationsByUser(userID uuid.UUID) ([]domain.Organization, error)
}
