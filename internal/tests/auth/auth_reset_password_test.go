package auth_test

import (
    "errors"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
    mockrepo "github.com/valeai/multitenant-auth-service/internal/tests/mocks/auth"
    "github.com/valeai/multitenant-auth-service/internal/auth"
    "github.com/valeai/multitenant-auth-service/internal/models"
    service "github.com/valeai/multitenant-auth-service/internal/services/auth"
)

func TestAuthService_ResetPassword(t *testing.T) {
    tests := []struct {
        name      string
        setup     func(u *mockrepo.MockUserAuthRepository, r *mockrepo.MockPasswordResetRepository)
        expectErr bool
    }{
        {
            name: "successfully reset password",
            setup: func(u *mockrepo.MockUserAuthRepository, r *mockrepo.MockPasswordResetRepository) {
                u.On("FindByEmail", "john@example.com").Return(&models.User{ID: 1}, nil)
                r.On("VerifyResetToken", int64(1), "token").Return(true, nil)
                u.On("UpdatePassword", int64(1), mock.AnythingOfType("string")).Return(nil)
                r.On("DeleteResetToken", int64(1), "token").Return(nil)
            },
            expectErr: false,
        },
        {
            name: "invalid email",
            setup: func(u *mockrepo.MockUserAuthRepository, _ *mockrepo.MockPasswordResetRepository) {
                u.On("FindByEmail", "john@example.com").Return(nil, nil)
            },
            expectErr: true,
        },
        {
            name: "token invalid",
            setup: func(u *mockrepo.MockUserAuthRepository, r *mockrepo.MockPasswordResetRepository) {
                u.On("FindByEmail", "john@example.com").Return(&models.User{ID: 1}, nil)
                r.On("VerifyResetToken", int64(1), "token").Return(false, nil)
            },
            expectErr: true,
        },
        {
            name: "update password fails",
            setup: func(u *mockrepo.MockUserAuthRepository, r *mockrepo.MockPasswordResetRepository) {
                u.On("FindByEmail", "john@example.com").Return(&models.User{ID: 1}, nil)
                r.On("VerifyResetToken", int64(1), "token").Return(true, nil)
                u.On("UpdatePassword", int64(1), mock.AnythingOfType("string")).Return(errors.New("fail"))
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
            err := svc.ResetPassword("john@example.com", "token", "newpass")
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

