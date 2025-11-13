package role

import (
    "testing"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type mockRoleRepo struct {
    rolesByID  map[uuid.UUID]*domain.Role
    rolesByOrg map[uuid.UUID][]domain.Role
    createErr  error
}

func newMockRoleRepo() *mockRoleRepo {
    return &mockRoleRepo{
        rolesByID:  make(map[uuid.UUID]*domain.Role),
        rolesByOrg: make(map[uuid.UUID][]domain.Role),
        createErr:  nil,
    }
}

func (m *mockRoleRepo) Create(r *domain.Role) error {
    if m.createErr != nil {
        return m.createErr
    }
    m.rolesByID[r.ID] = r
    if r.OrganizationID != nil {
        list := m.rolesByOrg[*r.OrganizationID]
        m.rolesByOrg[*r.OrganizationID] = append(list, *r)
    }
    return nil
}

func (m *mockRoleRepo) FindByID(id uuid.UUID) (*domain.Role, error) {
    return m.rolesByID[id], nil
}

func (m *mockRoleRepo) ListByOrganization(orgID uuid.UUID) ([]domain.Role, error) {
    return m.rolesByOrg[orgID], nil
}

var _ repo.RoleRepository = (*mockRoleRepo)(nil)

func TestCreateRole_Success(t *testing.T) {
    repo := newMockRoleRepo()
    service := NewRoleService(repo)

    orgID := uuid.New()

    role, err := service.CreateRole("Admin", "Full access", &orgID)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if role.Name != "Admin" {
        t.Fatalf("expected name Admin, got %s", role.Name)
    }

    if repo.rolesByID[role.ID] == nil {
        t.Fatalf("role was not stored")
    }
}

func TestCreateRole_NameRequired(t *testing.T) {
    repo := newMockRoleRepo()
    service := NewRoleService(repo)

    orgID := uuid.New()

    _, err := service.CreateRole("", "desc", &orgID)
    if err != ErrRoleNameRequired {
        t.Fatalf("expected ErrRoleNameRequired, got %v", err)
    }
}

func TestGetRoleByID(t *testing.T) {
    repo := newMockRoleRepo()
    service := NewRoleService(repo)

    id := uuid.New()

    r := &domain.Role{
        ID:          id,
        Name:        "Tester",
        Description: "Tests things",
    }

    repo.rolesByID[id] = r

    result, err := service.GetRoleByID(id)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if result == nil || result.ID != id {
        t.Fatalf("failed to return role by ID")
    }
}

func TestListRolesByOrganization(t *testing.T) {
    repo := newMockRoleRepo()
    service := NewRoleService(repo)

    orgID := uuid.New()

    _, _ = service.CreateRole("R1", "d1", &orgID)
    _, _ = service.CreateRole("R2", "d2", &orgID)

    list, err := service.ListRolesByOrganization(orgID)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if len(list) != 2 {
        t.Fatalf("expected 2 roles, got %d", len(list))
    }
}
