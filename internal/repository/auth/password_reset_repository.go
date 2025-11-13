package auth

type PasswordResetRepository interface {
    CreateResetToken(userID int64, token string) error
    VerifyResetToken(userID int64, token string) (bool, error)
    DeleteResetToken(userID int64, token string) error
}

