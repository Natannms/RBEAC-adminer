package role

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type RoleAdapter struct {
    Conn any
}

func NewRoleAdapter(conn any) repo.RoleRepository {
    return &RoleAdapter{Conn: conn}
}

func (a *RoleAdapter) Create(r *domain.Role) error { panic("not implemented") }
func (a *RoleAdapter) FindByID(id uuid.UUID) (*domain.Role, error) { panic("not implemented") }
func (a *RoleAdapter) ListByOrganization(orgID uuid.UUID) ([]domain.Role, error) { panic("not implemented") }

