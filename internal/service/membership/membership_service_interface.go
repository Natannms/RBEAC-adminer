package membership

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type MembershipService interface {
    AddUserToOrganization(userID, orgID, roleID uuid.UUID) error
    GetMembership(userID, orgID uuid.UUID) (*domain.OrganizationMembership, error)
    ListMembers(orgID uuid.UUID) ([]domain.OrganizationMembership, error)
}

