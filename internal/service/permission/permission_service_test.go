package permission

import (
    "testing"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type mockPermissionRepo struct {
    permsByKey map[string]*domain.Permission
    createErr  error
}

func newMockPermissionRepo() *mockPermissionRepo {
    return &mockPermissionRepo{
        permsByKey: make(map[string]*domain.Permission),
        createErr:  nil,
    }
}

func (m *mockPermissionRepo) Create(p *domain.Permission) error {
    if m.createErr != nil {
        return m.createErr
    }
    m.permsByKey[p.Key] = p
    return nil
}

func (m *mockPermissionRepo) ListAll() ([]domain.Permission, error) {
    var list []domain.Permission
    for _, p := range m.permsByKey {
        list = append(list, *p)
    }
    return list, nil
}

func (m *mockPermissionRepo) FindByKey(key string) (*domain.Permission, error) {
    return m.permsByKey[key], nil
}

func TestCreatePermission_Success(t *testing.T) {
    repo := newMockPermissionRepo()
    service := NewPermissionService(repo)

    perm, err := service.CreatePermission("user.read", "read user data")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if perm.Key != "user.read" {
        t.Fatalf("expected key user.read, got %s", perm.Key)
    }

    if repo.permsByKey["user.read"] == nil {
        t.Fatalf("permission was not stored")
    }
}

func TestCreatePermission_KeyRequired(t *testing.T) {
    repo := newMockPermissionRepo()
    service := NewPermissionService(repo)

    _, err := service.CreatePermission("", "desc")
    if err != ErrPermissionKeyRequired {
        t.Fatalf("expected ErrPermissionKeyRequired, got %v", err)
    }
}

func TestCreatePermission_DuplicateReturnsExisting(t *testing.T) {
    repo := newMockPermissionRepo()
    service := NewPermissionService(repo)

    first, _ := service.CreatePermission("user.update", "desc1")

    second, err := service.CreatePermission("user.update", "desc2")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if first.ID != second.ID {
        t.Fatalf("expected same permission instance, got different IDs")
    }
}

func TestListPermissions(t *testing.T) {
    repo := newMockPermissionRepo()
    service := NewPermissionService(repo)

    _ = repo.Create(&domain.Permission{ID: uuid.New(), Key: "p1"})
    _ = repo.Create(&domain.Permission{ID: uuid.New(), Key: "p2"})

    list, err := service.ListPermissions()
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if len(list) != 2 {
        t.Fatalf("expected 2 permissions, got %d", len(list))
    }
}

func TestGetPermissionByKey(t *testing.T) {
    repo := newMockPermissionRepo()
    service := NewPermissionService(repo)

    repo.permsByKey["user.delete"] = &domain.Permission{
        ID:  uuid.New(),
        Key: "user.delete",
    }

    perm, err := service.GetPermissionByKey("user.delete")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if perm == nil || perm.Key != "user.delete" {
        t.Fatalf("permission not returned")
    }
}

