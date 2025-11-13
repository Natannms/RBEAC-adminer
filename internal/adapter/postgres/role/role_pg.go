package role

import (
    "errors"

    "gorm.io/gorm"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type PostgresRoleAdapter struct {
    DB *gorm.DB
}

func NewPostgresRoleAdapter(db *gorm.DB) repo.RoleRepository {
    return &PostgresRoleAdapter{DB: db}
}

func (a *PostgresRoleAdapter) Create(r *domain.Role) error {
    return a.DB.Create(r).Error
}

func (a *PostgresRoleAdapter) FindByID(id uuid.UUID) (*domain.Role, error) {
    var role domain.Role
    err := a.DB.First(&role, "id = ?", id).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &role, nil
}

func (a *PostgresRoleAdapter) ListByOrganization(orgID uuid.UUID) ([]domain.Role, error) {
    var roles []domain.Role

    err := a.DB.Where("organization_id = ?", orgID).Find(&roles).Error
    if err != nil {
        return nil, err
    }

    return roles, nil
}
