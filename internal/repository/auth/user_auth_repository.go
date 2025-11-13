package auth

import "github.com/valeai/multitenant-auth-service/internal/models"

type UserAuthRepository interface {
    CreateUser(user *models.User) (*models.User, error)
    FindByEmail(email string) (*models.User, error)
    FindByID(id int64) (*models.User, error)
    UpdatePassword(userID int64, hashedPassword string) error
}

