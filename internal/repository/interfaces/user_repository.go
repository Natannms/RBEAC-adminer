package interfaces

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

type UserRepository interface {
    Create(user *domain.User) error
    FindByID(id uuid.UUID) (*domain.User, error)
    FindByProviderUserID(provider string, providerUserID string) (*domain.User, error)
    FindByEmail(email string) (*domain.User, error)
}

