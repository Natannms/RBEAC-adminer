package user

import (
    "errors"

    "gorm.io/gorm"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type PostgresUserAdapter struct {
    DB *gorm.DB
}

func NewPostgresUserAdapter(db *gorm.DB) repo.UserRepository {
    return &PostgresUserAdapter{DB: db}
}

func (a *PostgresUserAdapter) Create(u *domain.User) error {
    return a.DB.Create(u).Error
}

func (a *PostgresUserAdapter) FindByID(id uuid.UUID) (*domain.User, error) {
    var user domain.User
    err := a.DB.First(&user, "id = ?", id).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &user, nil
}

func (a *PostgresUserAdapter) FindByProviderUserID(provider, providerUserID string) (*domain.User, error) {
    var user domain.User
    err := a.DB.Where("provider = ? AND provider_user_id = ?", provider, providerUserID).First(&user).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &user, nil
}

func (a *PostgresUserAdapter) FindByEmail(email string) (*domain.User, error) {
    var user domain.User
    err := a.DB.Where("email = ?", email).First(&user).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &user, nil
}
