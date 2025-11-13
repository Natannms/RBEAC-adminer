package models

import "time"

type User struct {
    ID        int64     `json:"id" gorm:"primaryKey"`
    Email     string    `json:"email" gorm:"unique"`
    Password  string    `json:"password"`
    Name      string    `json:"name"`
    CreatedAt time.Time
    UpdatedAt time.Time
}

func (User) TableName() string { return "auth_users" }
