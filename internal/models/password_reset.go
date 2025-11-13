package models

import "time"

type PasswordReset struct {
    ID        int64     `gorm:"primaryKey"`
    UserID    int64     `gorm:"index"`
    Token     string    `gorm:"uniqueIndex"`
    CreatedAt time.Time
    ExpiresAt time.Time
}

