package membership

import (
    "testing"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type mockMembershipRepo struct {
    memberships []domain.OrganizationMembership
    addErr      error
}

func newMockMembershipRepo() *mockMembershipRepo {
    return &mockMembershipRepo{
        memberships: []domain.OrganizationMembership{},
        addErr:      nil,
    }
}

func (m *mockMembershipRepo) Add(mem *domain.OrganizationMembership) error {
    if m.addErr != nil {
        return m.addErr
    }
    m.memberships = append(m.memberships, *mem)
    return nil
}

func (m *mockMembershipRepo) FindByUserAndOrg(userID, orgID uuid.UUID) (*domain.OrganizationMembership, error) {
    for _, mem := range m.memberships {
        if mem.UserID == userID && mem.OrganizationID == orgID {
            return &mem, nil
        }
    }
    return nil, nil
}

func (m *mockMembershipRepo) ListMembers(orgID uuid.UUID) ([]domain.OrganizationMembership, error) {
    var list []domain.OrganizationMembership
    for _, mem := range m.memberships {
        if mem.OrganizationID == orgID {
            list = append(list, mem)
        }
    }
    return list, nil
}

var _ repo.MembershipRepository = (*mockMembershipRepo)(nil)

func TestAddUserToOrganization_Success(t *testing.T) {
    repo := newMockMembershipRepo()
    service := NewMembershipService(repo)

    userID := uuid.New()
    orgID := uuid.New()
    roleID := uuid.New()

    err := service.AddUserToOrganization(userID, orgID, roleID)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if len(repo.memberships) != 1 {
        t.Fatalf("expected 1 membership, got %d", len(repo.memberships))
    }
}

func TestAddUserToOrganization_Duplicate(t *testing.T) {
    repo := newMockMembershipRepo()
    service := NewMembershipService(repo)

    userID := uuid.New()
    orgID := uuid.New()
    roleID := uuid.New()

    _ = service.AddUserToOrganization(userID, orgID, roleID)

    err := service.AddUserToOrganization(userID, orgID, roleID)

    if err != ErrMembershipAlreadyExists {
        t.Fatalf("expected ErrMembershipAlreadyExists, got %v", err)
    }
}

func TestGetMembership(t *testing.T) {
    repo := newMockMembershipRepo()
    service := NewMembershipService(repo)

    userID := uuid.New()
    orgID := uuid.New()
    roleID := uuid.New()

    _ = service.AddUserToOrganization(userID, orgID, roleID)

    mem, err := service.GetMembership(userID, orgID)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if mem == nil {
        t.Fatalf("expected membership to exist")
    }
}

func TestListMembers(t *testing.T) {
    repo := newMockMembershipRepo()
    service := NewMembershipService(repo)

    orgID := uuid.New()

    _ = service.AddUserToOrganization(uuid.New(), orgID, uuid.New())
    _ = service.AddUserToOrganization(uuid.New(), orgID, uuid.New())

    list, err := service.ListMembers(orgID)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if len(list) != 2 {
        t.Fatalf("expected 2 members, got %d", len(list))
    }
}

