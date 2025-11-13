package auth

type AuthRepositoryGroup struct {
    User          UserAuthRepository
    PasswordReset PasswordResetRepository
}

