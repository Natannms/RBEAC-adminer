package auth

import (
    "errors"
    "time"

    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/auth"
    "gorm.io/gorm"
)

type PostgresPasswordResetRepository struct {
    db *gorm.DB
}

func NewPostgresPasswordResetRepository(db *gorm.DB) repo.PasswordResetRepository {
    return &PostgresPasswordResetRepository{db: db}
}

func (r *PostgresPasswordResetRepository) CreateResetToken(userID int64, token string) error {
    reset := &models.PasswordReset{
        UserID:    userID,
        Token:     token,
        CreatedAt: time.Now(),
        ExpiresAt: time.Now().Add(1 * time.Hour),
    }
    return r.db.Create(reset).Error
}

func (r *PostgresPasswordResetRepository) VerifyResetToken(userID int64, token string) (bool, error) {
    var reset models.PasswordReset
    err := r.db.Where("user_id = ? AND token = ?", userID, token).First(&reset).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return false, nil
    }
    if err != nil {
        return false, err
    }
    if time.Now().After(reset.ExpiresAt) {
        return false, nil
    }
    return true, nil
}

func (r *PostgresPasswordResetRepository) DeleteResetToken(userID int64, token string) error {
    return r.db.Where("user_id = ? AND token = ?", userID, token).Delete(&models.PasswordReset{}).Error
}

