package user

import (
    "errors"
    "testing"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type mockUserRepo struct {
    usersByEmail map[string]*domain.User
    usersByID    map[uuid.UUID]*domain.User

    createErr error
}

func newMockUserRepo() *mockUserRepo {
    return &mockUserRepo{
        usersByEmail: make(map[string]*domain.User),
        usersByID:    make(map[uuid.UUID]*domain.User),
        createErr:    nil,
    }
}

func (m *mockUserRepo) Create(u *domain.User) error {
    if m.createErr != nil {
        return m.createErr
    }
    m.usersByEmail[u.Email] = u
    m.usersByID[u.ID] = u
    return nil
}

func (m *mockUserRepo) FindByID(id uuid.UUID) (*domain.User, error) {
    return m.usersByID[id], nil
}

func (m *mockUserRepo) FindByProviderUserID(provider, providerUserID string) (*domain.User, error) {
    return nil, nil
}

func (m *mockUserRepo) FindByEmail(email string) (*domain.User, error) {
    return m.usersByEmail[email], nil
}

var _ repo.UserRepository = (*mockUserRepo)(nil)
var _ = errors.New

func TestCreateUser_Success(t *testing.T) {
    repo := newMockUserRepo()
    service := NewUserService(repo)

    user, err := service.CreateUser("clerk", "123", "Natan", "natan@example.com")

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if user.Email != "natan@example.com" {
        t.Errorf("expected email natan@example.com, got %s", user.Email)
    }

    if repo.usersByEmail["natan@example.com"] == nil {
        t.Fatalf("user was not stored in repo")
    }
}

func TestCreateUser_InvalidEmail(t *testing.T) {
    repo := newMockUserRepo()
    service := NewUserService(repo)

    _, err := service.CreateUser("clerk", "123", "test", "invalid-email")

    if err != ErrInvalidEmail {
        t.Fatalf("expected ErrInvalidEmail, got %v", err)
    }
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
    repo := newMockUserRepo()
    service := NewUserService(repo)

    _, _ = service.CreateUser("clerk", "1", "name", "email@example.com")

    _, err := service.CreateUser("clerk", "2", "name", "email@example.com")

    if err != ErrUserExists {
        t.Fatalf("expected ErrUserExists, got %v", err)
    }
}

func TestGetUserByEmail(t *testing.T) {
    repo := newMockUserRepo()
    service := NewUserService(repo)

    u := &domain.User{
        ID:    uuid.New(),
        Name:  "Test",
        Email: "test@example.com",
    }

    repo.usersByEmail[u.Email] = u

    result, err := service.GetUserByEmail("test@example.com")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if result == nil || result.Email != "test@example.com" {
        t.Fatalf("failed to fetch user by email")
    }
}

