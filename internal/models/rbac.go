package models

import "time"

type Permission struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"uniqueIndex;size:100;not null"`
    Key       string    `gorm:"uniqueIndex;size:150;not null"`
    CreatedAt time.Time
}

type Role struct {
    ID        uint      `gorm:"primaryKey"`
    Name      string    `gorm:"uniqueIndex;size:100;not null"`
    Key       string    `gorm:"uniqueIndex;size:150;not null"`
    CreatedAt time.Time
}

type RolePermission struct {
    RoleID       uint `gorm:"primaryKey"`
    PermissionID uint `gorm:"primaryKey"`
}

type UserRole struct {
    UserID uint `gorm:"primaryKey"`
    RoleID uint `gorm:"primaryKey"`
}

type UserPermission struct {
    UserID       uint `gorm:"primaryKey"`
    PermissionID uint `gorm:"primaryKey"`
}

