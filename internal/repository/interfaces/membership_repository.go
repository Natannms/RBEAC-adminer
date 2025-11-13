package interfaces

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type MembershipRepository interface {
    Add(m *domain.OrganizationMembership) error
    FindByUserAndOrg(userID, orgID uuid.UUID) (*domain.OrganizationMembership, error)
    ListMembers(orgID uuid.UUID) ([]domain.OrganizationMembership, error)
}

