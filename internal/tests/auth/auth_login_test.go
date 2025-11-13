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

func TestAuthService_Login(t *testing.T) {
    tests := []struct {
        name      string
        setup     func(u *mockrepo.MockUserAuthRepository)
        expectErr bool
    }{
        {
            name: "login success",
            setup: func(u *mockrepo.MockUserAuthRepository) {
                hashed, _ := auth.HashPassword("1234")
                u.On("FindByEmail", "john@example.com").Return(&models.User{ID: 1, Email: "john@example.com", Password: hashed}, nil)
            },
            expectErr: false,
        },
        {
            name: "email not found",
            setup: func(u *mockrepo.MockUserAuthRepository) {
                u.On("FindByEmail", "john@example.com").Return(nil, nil)
            },
            expectErr: true,
        },
        {
            name: "invalid password",
            setup: func(u *mockrepo.MockUserAuthRepository) {
                u.On("FindByEmail", "john@example.com").Return(&models.User{ID: 1, Email: "john@example.com", Password: "wrong-hash"}, nil)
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
            _, _, err := svc.Login("john@example.com", "1234")
            if tt.expectErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
            userRepo.AssertExpectations(t)
        })
    }
}

