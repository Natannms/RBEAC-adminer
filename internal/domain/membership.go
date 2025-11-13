package domain

import (
    "time"

    "github.com/google/uuid"
)

type OrganizationMembership struct {
    ID             uuid.UUID    `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    OrganizationID uuid.UUID    `gorm:"type:uuid;not null;index"`
    Organization   Organization `gorm:"-"`
    UserID         uuid.UUID    `gorm:"type:uuid;not null;index"`
    User           User         `gorm:"-"`
    RoleID         uuid.UUID    `gorm:"type:uuid;not null;index"`
    Role           Role         `gorm:"-"`
    IsActive       bool         `gorm:"not null;default:true"`
    CreatedAt      time.Time    `gorm:"not null;default:now()"`
    UpdatedAt      time.Time    `gorm:"not null;default:now()"`
}
