package auth_test

import (
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    mockrepo "github.com/valeai/multitenant-auth-service/internal/tests/mocks/auth"
    "github.com/valeai/multitenant-auth-service/internal/auth"
    "github.com/valeai/multitenant-auth-service/internal/models"
    service "github.com/valeai/multitenant-auth-service/internal/services/auth"
)

func TestAuthService_CreateResetToken(t *testing.T) {
    tests := []struct {
        name      string
        setup     func(u *mockrepo.MockUserAuthRepository, r *mockrepo.MockPasswordResetRepository)
        expectErr bool
    }{
        {
            name: "success generate reset token",
            setup: func(u *mockrepo.MockUserAuthRepository, r *mockrepo.MockPasswordResetRepository) {
                u.On("FindByEmail", "john@example.com").Return(&models.User{ID: 1}, nil)
                r.On("CreateResetToken", int64(1), mock.AnythingOfType("string")).Return(nil)
            },
            expectErr: false,
        },
        {
            name: "user not found",
            setup: func(u *mockrepo.MockUserAuthRepository, _ *mockrepo.MockPasswordResetRepository) {
                u.On("FindByEmail", "john@example.com").Return(nil, nil)
            },
            expectErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            userRepo := new(mockrepo.MockUserAuthRepository)
            resetRepo := new(mockrepo.MockPasswordResetRepository)
            tt.setup(userRepo, resetRepo)
            group := mockrepo.BuildMockGroup(userRepo, resetRepo)
            jwtManager := auth.NewJWTManager("secret", time.Minute)
            svc := service.NewAuthService(group, jwtManager)
            _, err := svc.CreateResetToken("john@example.com")
            if tt.expectErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
            userRepo.AssertExpectations(t)
            resetRepo.AssertExpectations(t)
        })
    }
}

