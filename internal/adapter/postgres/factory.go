package postgres

import (
    userpg "github.com/valeai/multitenant-auth-service/internal/adapter/postgres/user"
    mempg "github.com/valeai/multitenant-auth-service/internal/adapter/postgres/membership"
    orgpg "github.com/valeai/multitenant-auth-service/internal/adapter/postgres/organization"
    permpg "github.com/valeai/multitenant-auth-service/internal/adapter/postgres/permission"
    rolepg "github.com/valeai/multitenant-auth-service/internal/adapter/postgres/role"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
    "gorm.io/gorm"
)

type PGFactory struct {
    DB *gorm.DB
}

func NewPGFactory(db *gorm.DB) *PGFactory {
    return &PGFactory{DB: db}
}

func (f *PGFactory) User() repo.UserRepository {
    return userpg.NewPostgresUserAdapter(f.DB)
}

func (f *PGFactory) Organization() repo.OrganizationRepository {
    return orgpg.NewPostgresOrganizationAdapter(f.DB)
}

func (f *PGFactory) Membership() repo.MembershipRepository {
    return mempg.NewPostgresMembershipAdapter(f.DB)
}

func (f *PGFactory) Role() repo.RoleRepository {
    return rolepg.NewPostgresRoleAdapter(f.DB)
}

func (f *PGFactory) Permission() repo.PermissionRepository {
    return permpg.NewPostgresPermissionAdapter(f.DB)
}

