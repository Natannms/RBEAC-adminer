package migrations

import (
    "gorm.io/gorm"
    "github.com/valeai/multitenant-auth-service/internal/models"
)

func MigrateRBAC(db *gorm.DB) error {
    return db.AutoMigrate(
        &models.Permission{},
        &models.Role{},
        &models.RolePermission{},
        &models.UserRole{},
        &models.UserPermission{},
    )
}

