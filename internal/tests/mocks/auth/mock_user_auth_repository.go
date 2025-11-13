package auth

import (
    "github.com/stretchr/testify/mock"
    "github.com/valeai/multitenant-auth-service/internal/models"
)

type MockUserAuthRepository struct {
    mock.Mock
}

func (m *MockUserAuthRepository) CreateUser(user *models.User) (*models.User, error) {
    args := m.Called(user)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserAuthRepository) FindByEmail(email string) (*models.User, error) {
    args := m.Called(email)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserAuthRepository) FindByID(id int64) (*models.User, error) {
    args := m.Called(id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockUserAuthRepository) UpdatePassword(id int64, hash string) error {
    args := m.Called(id, hash)
    return args.Error(0)
}

func AnyUser() interface{} { return mock.AnythingOfType("*models.User") }

