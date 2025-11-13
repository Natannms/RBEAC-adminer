package integration

import (
    "log"

    "gorm.io/gorm"

    "github.com/valeai/multitenant-auth-service/internal/models"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

func RunMigrations(db *gorm.DB) {
    _ = db.Exec(`CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`).Error
    _ = db.Exec(`CREATE EXTENSION IF NOT EXISTS "pgcrypto";`).Error
    _ = db.Exec(`DROP TABLE IF EXISTS role_permissions CASCADE;`).Error
    _ = db.Exec(`DROP TABLE IF EXISTS user_permissions CASCADE;`).Error
    _ = db.Exec(`DROP TABLE IF EXISTS user_roles CASCADE;`).Error
    _ = db.Exec(`DROP TABLE IF EXISTS permissions CASCADE;`).Error
    _ = db.Exec(`DROP TABLE IF EXISTS roles CASCADE;`).Error
    err := db.AutoMigrate(
        &models.User{},
        &models.PasswordReset{},
        &models.Permission{},
        &models.Role{},
        &models.RolePermission{},
        &models.UserRole{},
        &models.UserPermission{},
        &models.OrganizationUserRole{},
        &models.OrganizationUserPermission{},
        &domain.Organization{},
        &domain.OrganizationMembership{},
    )
    if err != nil {
        log.Fatalf("Erro aplicando migrations de teste: %v", err)
    }
}
