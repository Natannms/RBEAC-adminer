package auth_test

import (
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    mockrepo "github.com/valeai/multitenant-auth-service/internal/tests/mocks/auth"
    "github.com/valeai/multitenant-auth-service/internal/auth"
    "github.com/valeai/multitenant-auth-service/internal/models"
    service "github.com/valeai/multitenant-auth-service/internal/services/auth"
)

func TestAuthService_Register(t *testing.T) {
    tests := []struct {
        name      string
        setup     func(u *mockrepo.MockUserAuthRepository)
        expectErr bool
    }{
        {
            name: "successfully register new user",
            setup: func(u *mockrepo.MockUserAuthRepository) {
                u.On("FindByEmail", "john@example.com").Return(nil, nil)
                u.On("CreateUser", mockrepo.AnyUser()).Return(&models.User{ID: 1, Email: "john@example.com", Name: "John"}, nil)
            },
            expectErr: false,
        },
        {
            name: "fail when email already exists",
            setup: func(u *mockrepo.MockUserAuthRepository) {
                u.On("FindByEmail", "john@example.com").Return(&models.User{ID: 99}, nil)
            },
            expectErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            userRepo := new(mockrepo.MockUserAuthRepository)
            resetRepo := new(mockrepo.MockPasswordResetRepository)
            tt.setup(userRepo)
            group := mockrepo.BuildMockGroup(userRepo, resetRepo)
            jwtManager := auth.NewJWTManager("secret", time.Minute)
            svc := service.NewAuthService(group, jwtManager)
            _, err := svc.Register("John", "john@example.com", "1234")
            if tt.expectErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
            userRepo.AssertExpectations(t)
        })
    }
}

