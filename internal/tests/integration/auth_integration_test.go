package integration

import (
    "os"
    "testing"
    "time"

    "github.com/stretchr/testify/assert"

    "github.com/valeai/multitenant-auth-service/internal/auth"
    postgresrepo "github.com/valeai/multitenant-auth-service/internal/repository/postgres/auth"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/auth"
    service "github.com/valeai/multitenant-auth-service/internal/services/auth"
)

func requireIntegration(t *testing.T) {
    if os.Getenv("INTEGRATION_TESTS") != "1" {
        t.Skip("integration tests disabled; set INTEGRATION_TESTS=1 to enable")
    }
}

func buildAuthService(t *testing.T) (*service.AuthService, repo.AuthRepositoryGroup, *auth.JWTManager) {
    t.Helper()
    requireIntegration(t)
    db := SetupTestDB()
    RunMigrations(db)
    CleanTables(db)
    userRepo := postgresrepo.NewPostgresUserAuthRepository(db)
    resetRepo := postgresrepo.NewPostgresPasswordResetRepository(db)
    group := repo.AuthRepositoryGroup{User: userRepo, PasswordReset: resetRepo}
    jwtManager := auth.NewJWTManager("secret", time.Hour)
    svc := service.NewAuthService(group, jwtManager)
    return svc, group, jwtManager
}

func TestIntegration_RegisterAndLogin(t *testing.T) {
    svc, _, _ := buildAuthService(t)
    user, err := svc.Register("John", "john@example.com", "1234")
    assert.NoError(t, err)
    assert.Equal(t, "john@example.com", user.Email)
    token, loggedUser, err := svc.Login("john@example.com", "1234")
    assert.NoError(t, err)
    assert.NotEmpty(t, token)
    assert.Equal(t, user.ID, loggedUser.ID)
}

func TestIntegration_RegisterDuplicateEmail(t *testing.T) {
    svc, _, _ := buildAuthService(t)
    _, _ = svc.Register("John", "john@example.com", "1234")
    _, err := svc.Register("John", "john@example.com", "9999")
    assert.Error(t, err)
}

func TestIntegration_CreateResetToken(t *testing.T) {
    svc, repos, _ := buildAuthService(t)
    user, _ := svc.Register("John", "john@example.com", "1234")
    token, err := svc.CreateResetToken("john@example.com")
    assert.NoError(t, err)
    assert.NotEmpty(t, token)
    valid, err := repos.PasswordReset.VerifyResetToken(user.ID, token)
    assert.NoError(t, err)
    assert.True(t, valid)
}

func TestIntegration_ResetPasswordFullFlow(t *testing.T) {
    svc, repos, _ := buildAuthService(t)
    user, err := svc.Register("John", "john@example.com", "1234")
    assert.NoError(t, err)
    token, err := svc.CreateResetToken("john@example.com")
    assert.NoError(t, err)
    err = svc.ResetPassword("john@example.com", token, "abcd")
    assert.NoError(t, err)
    token2, loggedUser, err := svc.Login("john@example.com", "abcd")
    assert.NoError(t, err)
    assert.NotEmpty(t, token2)
    assert.Equal(t, user.ID, loggedUser.ID)
    valid, _ := repos.PasswordReset.VerifyResetToken(user.ID, token)
    assert.False(t, valid)
}

func TestIntegration_GetMe(t *testing.T) {
    svc, _, jwt := buildAuthService(t)
    user, _ := svc.Register("John", "john@example.com", "1234")
    token, _, _ := svc.Login("john@example.com", "1234")
    claims, err := jwt.Verify(token)
    assert.NoError(t, err)
    me, err := svc.GetMe(claims.UserID)
    assert.NoError(t, err)
    assert.Equal(t, user.Email, me.Email)
}

