package domain

import (
    "time"

    "github.com/google/uuid"
)

type Permission struct {
    ID          uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    Key         string    `gorm:"type:varchar(255);not null;uniqueIndex"`
    Description string    `gorm:"type:text;not null"`
    CreatedAt   time.Time `gorm:"not null;default:now()"`
    UpdatedAt   time.Time `gorm:"not null;default:now()"`
}

type Role struct {
    ID             uuid.UUID     `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
    OrganizationID *uuid.UUID    `gorm:"type:uuid;index"`
    Organization   *Organization `gorm:"foreignKey:OrganizationID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
    Name           string        `gorm:"type:varchar(100);not null"`
    Description    string        `gorm:"type:text;not null"`
    CreatedAt      time.Time     `gorm:"not null;default:now()"`
    UpdatedAt      time.Time     `gorm:"not null;default:now()"`
}

type RolePermission struct {
    RoleID       uuid.UUID  `gorm:"type:uuid;primaryKey"`
    Role         Role       `gorm:"foreignKey:RoleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
    PermissionID uuid.UUID  `gorm:"type:uuid;primaryKey"`
    Permission   Permission `gorm:"foreignKey:PermissionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
    CreatedAt    time.Time  `gorm:"not null;default:now()"`
}

