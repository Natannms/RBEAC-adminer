package user

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type UserService interface {
    CreateUser(provider, providerUserID, name, email string) (*domain.User, error)
    GetUserByID(id uuid.UUID) (*domain.User, error)
    GetUserByEmail(email string) (*domain.User, error)
}

