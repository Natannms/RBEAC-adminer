package auth

import (
    "errors"

    coreauth "github.com/valeai/multitenant-auth-service/internal/auth"
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/auth"
)

type AuthService struct {
    repo       repo.AuthRepositoryGroup
    jwtManager *coreauth.JWTManager
}

func NewAuthService(repositoryGroup repo.AuthRepositoryGroup, jwtManager *coreauth.JWTManager) *AuthService {
    return &AuthService{repo: repositoryGroup, jwtManager: jwtManager}
}

func (s *AuthService) Register(name, email, password string) (*models.User, error) {
    existing, _ := s.repo.User.FindByEmail(email)
    if existing != nil {
        return nil, errors.New("email already registered")
    }
    hashed, err := coreauth.HashPassword(password)
    if err != nil {
        return nil, err
    }
    newUser := &models.User{Name: name, Email: email, Password: hashed}
    createdUser, err := s.repo.User.CreateUser(newUser)
    if err != nil {
        return nil, err
    }
    return createdUser, nil
}

func (s *AuthService) Login(email, password string) (string, *models.User, error) {
    user, err := s.repo.User.FindByEmail(email)
    if err != nil || user == nil {
        return "", nil, errors.New("invalid credentials")
    }
    if !coreauth.CheckPasswordHash(password, user.Password) {
        return "", nil, errors.New("invalid credentials")
    }
    token, err := s.jwtManager.Generate(user.ID, 0)
    if err != nil {
        return "", nil, err
    }
    return token, user, nil
}

func (s *AuthService) CreateResetToken(email string) (string, error) {
    user, err := s.repo.User.FindByEmail(email)
    if err != nil || user == nil {
        return "", errors.New("user not found")
    }
    token := coreauth.GenerateRandomToken(32)
    if err := s.repo.PasswordReset.CreateResetToken(user.ID, token); err != nil {
        return "", err
    }
    return token, nil
}

func (s *AuthService) ResetPassword(email, token, newPassword string) error {
    user, err := s.repo.User.FindByEmail(email)
    if err != nil || user == nil {
        return errors.New("user not found")
    }
    valid, err := s.repo.PasswordReset.VerifyResetToken(user.ID, token)
    if err != nil || !valid {
        return errors.New("invalid or expired token")
    }
    hashed, err := coreauth.HashPassword(newPassword)
    if err != nil {
        return err
    }
    if err := s.repo.User.UpdatePassword(user.ID, hashed); err != nil {
        return err
    }
    _ = s.repo.PasswordReset.DeleteResetToken(user.ID, token)
    return nil
}

func (s *AuthService) GetMe(userID int64) (*models.User, error) {
    user, err := s.repo.User.FindByID(userID)
    if err != nil || user == nil {
        return nil, errors.New("user not found")
    }
    return user, nil
}

