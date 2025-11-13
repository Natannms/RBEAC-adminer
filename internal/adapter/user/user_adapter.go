package user

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type UserAdapter struct {
    Conn any
}

func NewUserAdapter(conn any) repo.UserRepository {
    return &UserAdapter{Conn: conn}
}

func (a *UserAdapter) Create(user *domain.User) error { panic("not implemented") }
func (a *UserAdapter) FindByID(id uuid.UUID) (*domain.User, error) { panic("not implemented") }
func (a *UserAdapter) FindByProviderUserID(provider, providerUserID string) (*domain.User, error) { panic("not implemented") }
func (a *UserAdapter) FindByEmail(email string) (*domain.User, error) { panic("not implemented") }

