package domain

import (
    "time"

    "github.com/google/uuid"
)

type User struct {
    ID             uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    Provider       string    `gorm:"type:varchar(50);not null"`
    ProviderUserID string    `gorm:"type:varchar(255);not null;uniqueIndex"`
    Email          string    `gorm:"type:varchar(255);not null;uniqueIndex"`
    Name           string    `gorm:"type:varchar(255);not null"`
    CreatedAt      time.Time `gorm:"not null;default:now()"`
    UpdatedAt      time.Time `gorm:"not null;default:now()"`
}
