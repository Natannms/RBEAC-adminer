package auth

import "github.com/stretchr/testify/mock"

type MockPasswordResetRepository struct {
    mock.Mock
}

func (m *MockPasswordResetRepository) CreateResetToken(userID int64, token string) error {
    args := m.Called(userID, token)
    return args.Error(0)
}

func (m *MockPasswordResetRepository) VerifyResetToken(userID int64, token string) (bool, error) {
    args := m.Called(userID, token)
    return args.Bool(0), args.Error(1)
}

func (m *MockPasswordResetRepository) DeleteResetToken(userID int64, token string) error {
    args := m.Called(userID, token)
    return args.Error(0)
}

