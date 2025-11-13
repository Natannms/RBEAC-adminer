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

func TestAuthService_GetMe(t *testing.T) {
    tests := []struct {
        name      string
        setup     func(u *mockrepo.MockUserAuthRepository)
        expectErr bool
    }{
        {
            name: "get user success",
            setup: func(u *mockrepo.MockUserAuthRepository) {
                u.On("FindByID", int64(1)).Return(&models.User{ID: 1, Email: "a@a.com"}, nil)
            },
            expectErr: false,
        },
        {
            name: "user not found",
            setup: func(u *mockrepo.MockUserAuthRepository) {
                u.On("FindByID", int64(1)).Return(nil, nil)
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
            _, err := svc.GetMe(1)
            if tt.expectErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
            userRepo.AssertExpectations(t)
        })
    }
}

