package models

import "time"

type OrganizationUserRole struct {
    ID             uint      `gorm:"primaryKey"`
    OrganizationID uint      `gorm:"index;not null"`
    UserID         uint      `gorm:"index;not null"`
    RoleID         uint      `gorm:"index;not null"`
    CreatedAt      time.Time
}

type OrganizationUserPermission struct {
    ID             uint      `gorm:"primaryKey"`
    OrganizationID uint      `gorm:"index;not null"`
    UserID         uint      `gorm:"index;not null"`
    PermissionID   uint      `gorm:"index;not null"`
    CreatedAt      time.Time
}

