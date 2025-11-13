package organization

import (
    "errors"
    "testing"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type mockOrganizationRepo struct {
    orgsByID   map[uuid.UUID]*domain.Organization
    orgsBySlug map[string]*domain.Organization
    createErr  error
    updateErr  error
}

func newMockOrganizationRepo() *mockOrganizationRepo {
    return &mockOrganizationRepo{
        orgsByID:   make(map[uuid.UUID]*domain.Organization),
        orgsBySlug: make(map[string]*domain.Organization),
        createErr:  nil,
    }
}

func (m *mockOrganizationRepo) Create(o *domain.Organization) error {
    if m.createErr != nil {
        return m.createErr
    }
    m.orgsByID[o.ID] = o
    m.orgsBySlug[o.Slug] = o
    return nil
}

func (m *mockOrganizationRepo) Update(o *domain.Organization) error {
    if m.updateErr != nil {
        return m.updateErr
    }
    m.orgsByID[o.ID] = o
    m.orgsBySlug[o.Slug] = o
    return nil
}

func (m *mockOrganizationRepo) FindByID(id uuid.UUID) (*domain.Organization, error) {
    return m.orgsByID[id], nil
}

func (m *mockOrganizationRepo) FindBySlug(slug string) (*domain.Organization, error) {
    return m.orgsBySlug[slug], nil
}

func (m *mockOrganizationRepo) ListAll() ([]domain.Organization, error) {
    var list []domain.Organization
    for _, o := range m.orgsByID {
        list = append(list, *o)
    }
    return list, nil
}

func (m *mockOrganizationRepo) ListByUser(userID uuid.UUID) ([]domain.Organization, error) {
    // simplistic: return all for tests
    var list []domain.Organization
    for _, o := range m.orgsByID {
        list = append(list, *o)
    }
    return list, nil
}

var _ = errors.New

func TestCreateOrganization_Success(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)

    ownerID := uuid.New()

    org, err := service.CreateOrganization(ownerID, "Vale AI")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if org.Name != "Vale AI" {
        t.Fatalf("expected name Vale AI, got %s", org.Name)
    }

    if org.Slug != "vale-ai" {
        t.Fatalf("expected slug vale-ai, got %s", org.Slug)
    }

    if repo.orgsBySlug["vale-ai"] == nil {
        t.Fatalf("organization was not stored")
    }
}

func TestCreateOrganization_NameRequired(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)

    _, err := service.CreateOrganization(uuid.New(), "")
    if err != ErrOrganizationNameRequired {
        t.Fatalf("expected ErrOrganizationNameRequired, got %v", err)
    }
}

func TestCreateOrganization_DuplicateSlug(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)

    owner := uuid.New()

    _, _ = service.CreateOrganization(owner, "Vale AI")

    _, err := service.CreateOrganization(owner, "Vale AI")
    if err != ErrSlugAlreadyExists {
        t.Fatalf("expected ErrSlugAlreadyExists, got %v", err)
    }
}

func TestGetOrganizationByID(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)

    id := uuid.New()

    org := &domain.Organization{
        ID:   id,
        Name: "Test Org",
        Slug: "test-org",
    }

    repo.orgsByID[id] = org

    result, err := service.GetOrganizationByID(id)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if result == nil || result.ID != id {
        t.Fatalf("organization not returned")
    }
}

func TestGetOrganizationBySlug(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)

    org := &domain.Organization{
        ID:   uuid.New(),
        Name: "Org",
        Slug: "org",
    }

    repo.orgsBySlug["org"] = org

    result, err := service.GetOrganizationBySlug("org")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if result == nil {
        t.Fatalf("organization not returned by slug")
    }
}

func TestUpdateOrganization_Success(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)
    owner := uuid.New()
    org, _ := service.CreateOrganization(owner, "Old Name")
    updated, err := service.UpdateOrganization(org.ID, "New Name")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if updated.Name != "New Name" {
        t.Fatalf("expected New Name, got %s", updated.Name)
    }
}

func TestUpdateOrganization_NotFound(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)
    _, err := service.UpdateOrganization(uuid.New(), "Name")
    if err == nil {
        t.Fatalf("expected error for not found")
    }
}

func TestListAllOrganizations(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)
    owner := uuid.New()
    _, _ = service.CreateOrganization(owner, "Org A")
    _, _ = service.CreateOrganization(owner, "Org B")
    list, err := service.ListAllOrganizations()
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(list) != 2 {
        t.Fatalf("expected 2, got %d", len(list))
    }
}

func TestListOrganizationsByUser(t *testing.T) {
    repo := newMockOrganizationRepo()
    service := NewOrganizationService(repo)
    owner := uuid.New()
    _, _ = service.CreateOrganization(owner, "Org A")
    list, err := service.ListOrganizationsByUser(uuid.New())
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(list) == 0 {
        t.Fatalf("expected non-empty list")
    }
}
