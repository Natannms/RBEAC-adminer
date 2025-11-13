package user

import (
    "errors"
    "strings"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

var (
    ErrInvalidEmail = errors.New("invalid email")
    ErrUserExists   = errors.New("a user with this email already exists")
)

type UserServiceImpl struct {
    userRepo repo.UserRepository
}

func NewUserService(userRepo repo.UserRepository) UserService {
    return &UserServiceImpl{
        userRepo: userRepo,
    }
}

func (s *UserServiceImpl) CreateUser(provider, providerUserID, name, email string) (*domain.User, error) {
    if !strings.Contains(email, "@") {
        return nil, ErrInvalidEmail
    }

    existing, err := s.userRepo.FindByEmail(email)
    if err != nil {
        return nil, err
    }
    if existing != nil {
        return nil, ErrUserExists
    }

    user := &domain.User{
        ID:             uuid.New(),
        Provider:       provider,
        ProviderUserID: providerUserID,
        Name:           name,
        Email:          email,
    }

    err = s.userRepo.Create(user)
    if err != nil {
        return nil, err
    }

    return user, nil
}

func (s *UserServiceImpl) GetUserByID(id uuid.UUID) (*domain.User, error) {
    return s.userRepo.FindByID(id)
}

func (s *UserServiceImpl) GetUserByEmail(email string) (*domain.User, error) {
    return s.userRepo.FindByEmail(email)
}
