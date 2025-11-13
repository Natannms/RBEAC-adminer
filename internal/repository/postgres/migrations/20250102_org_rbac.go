package migrations

import (
    "gorm.io/gorm"
    "github.com/valeai/multitenant-auth-service/internal/models"
)

func MigrateOrgRBAC(db *gorm.DB) error {
    return db.AutoMigrate(
        &models.OrganizationUserRole{},
        &models.OrganizationUserPermission{},
    )
}

