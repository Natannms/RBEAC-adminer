package membership

import (
    "errors"

    "gorm.io/gorm"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/domain"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type PostgresMembershipAdapter struct {
    DB *gorm.DB
}

func NewPostgresMembershipAdapter(db *gorm.DB) repo.MembershipRepository {
    return &PostgresMembershipAdapter{DB: db}
}

func (a *PostgresMembershipAdapter) Add(m *domain.OrganizationMembership) error {
    return a.DB.Create(m).Error
}

func (a *PostgresMembershipAdapter) FindByUserAndOrg(userID, orgID uuid.UUID) (*domain.OrganizationMembership, error) {
    var membership domain.OrganizationMembership

    err := a.DB.Where("user_id = ? AND organization_id = ?", userID, orgID).First(&membership).Error

    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }

    return &membership, nil
}

func (a *PostgresMembershipAdapter) ListMembers(orgID uuid.UUID) ([]domain.OrganizationMembership, error) {
    var members []domain.OrganizationMembership

    err := a.DB.Where("organization_id = ?", orgID).Preload("User").Preload("Role").Find(&members).Error
    if err != nil {
        return nil, err
    }

    return members, nil
}
