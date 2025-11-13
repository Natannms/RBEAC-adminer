package auth

import (
    "errors"

    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/auth"
    "gorm.io/gorm"
)

type PostgresUserAuthRepository struct {
    db *gorm.DB
}

func NewPostgresUserAuthRepository(db *gorm.DB) repo.UserAuthRepository {
    return &PostgresUserAuthRepository{db: db}
}

func (r *PostgresUserAuthRepository) CreateUser(user *models.User) (*models.User, error) {
    if err := r.db.Create(user).Error; err != nil {
        return nil, err
    }
    return user, nil
}

func (r *PostgresUserAuthRepository) FindByEmail(email string) (*models.User, error) {
    var user models.User
    err := r.db.Where("email = ?", email).First(&user).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    return &user, err
}

func (r *PostgresUserAuthRepository) FindByID(id int64) (*models.User, error) {
    var user models.User
    err := r.db.First(&user, id).Error
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    return &user, err
}

func (r *PostgresUserAuthRepository) UpdatePassword(userID int64, hashedPassword string) error {
    return r.db.Model(&models.User{}).Where("id = ?", userID).Update("password", hashedPassword).Error
}

