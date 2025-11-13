package organization

import (
    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type OrganizationAdapter struct {
    Conn any
}

func NewOrganizationAdapter(conn any) repo.OrganizationRepository {
    return &OrganizationAdapter{Conn: conn}
}

func (a *OrganizationAdapter) Create(org *domain.Organization) error { panic("not implemented") }
func (a *OrganizationAdapter) FindByID(id uuid.UUID) (*domain.Organization, error) { panic("not implemented") }
func (a *OrganizationAdapter) FindBySlug(slug string) (*domain.Organization, error) { panic("not implemented") }
func (a *OrganizationAdapter) Update(org *domain.Organization) error { panic("not implemented") }
func (a *OrganizationAdapter) ListAll() ([]domain.Organization, error) { panic("not implemented") }
func (a *OrganizationAdapter) ListByUser(userID uuid.UUID) ([]domain.Organization, error) { panic("not implemented") }
