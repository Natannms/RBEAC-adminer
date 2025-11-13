package domain

import (
    "time"

    "github.com/google/uuid"
)

type Organization struct {
    ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    Name        string    `gorm:"type:varchar(255);not null"`
    Slug        string    `gorm:"type:varchar(255);not null;uniqueIndex"`
    OwnerUserID uuid.UUID `gorm:"type:uuid;not null"`
    OwnerUser   User      `gorm:"-"`
    CreatedAt   time.Time `gorm:"not null;default:now()"`
    UpdatedAt   time.Time `gorm:"not null;default:now()"`
}
