package auth

import repo "github.com/valeai/multitenant-auth-service/internal/repository/auth"

func BuildMockGroup(u *MockUserAuthRepository, r *MockPasswordResetRepository) repo.AuthRepositoryGroup {
    return repo.AuthRepositoryGroup{User: u, PasswordReset: r}
}

