package membership

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

var (
    ErrMembershipAlreadyExists = errorString("membership already exists")
)

type errorString string

func (e errorString) Error() string { return string(e) }

type MembershipServiceImpl struct {
    repo repo.MembershipRepository
}

func NewMembershipService(r repo.MembershipRepository) MembershipService {
    return &MembershipServiceImpl{repo: r}
}

func (s *MembershipServiceImpl) AddUserToOrganization(userID, orgID, roleID uuid.UUID) error {
    existing, err := s.repo.FindByUserAndOrg(userID, orgID)
    if err != nil {
        return err
    }
    if existing != nil {
        return ErrMembershipAlreadyExists
    }

    mem := &domain.OrganizationMembership{
        OrganizationID: orgID,
        UserID:         userID,
        RoleID:         roleID,
        IsActive:       true,
    }
    return s.repo.Add(mem)
}

func (s *MembershipServiceImpl) GetMembership(userID, orgID uuid.UUID) (*domain.OrganizationMembership, error) {
    return s.repo.FindByUserAndOrg(userID, orgID)
}

func (s *MembershipServiceImpl) ListMembers(orgID uuid.UUID) ([]domain.OrganizationMembership, error) {
    return s.repo.ListMembers(orgID)
}
