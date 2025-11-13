package organization

import (
    "errors"

    "gorm.io/gorm"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type PostgresOrganizationAdapter struct {
    DB *gorm.DB
}

func NewPostgresOrganizationAdapter(db *gorm.DB) repo.OrganizationRepository {
    return &PostgresOrganizationAdapter{DB: db}
}

func (a *PostgresOrganizationAdapter) Create(org *domain.Organization) error {
    return a.DB.Create(org).Error
}

func (a *PostgresOrganizationAdapter) Update(org *domain.Organization) error {
    return a.DB.Save(org).Error
}

func (a *PostgresOrganizationAdapter) FindByID(id uuid.UUID) (*domain.Organization, error) {
    var org domain.Organization
    err := a.DB.First(&org, "id = ?", id).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &org, nil
}

func (a *PostgresOrganizationAdapter) FindBySlug(slug string) (*domain.Organization, error) {
    var org domain.Organization
    err := a.DB.Where("slug = ?", slug).First(&org).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &org, nil
}

func (a *PostgresOrganizationAdapter) ListAll() ([]domain.Organization, error) {
    var orgs []domain.Organization
    if err := a.DB.Find(&orgs).Error; err != nil {
        return nil, err
    }
    return orgs, nil
}

func (a *PostgresOrganizationAdapter) ListByUser(userID uuid.UUID) ([]domain.Organization, error) {
    var orgs []domain.Organization
    err := a.DB.
        Table("organizations").
        Joins("JOIN organization_memberships m ON m.organization_id = organizations.id").
        Where("m.user_id = ?", userID).
        Find(&orgs).
        Error
    if err != nil {
        return nil, err
    }
    return orgs, nil
}
