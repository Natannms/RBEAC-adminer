package seeds

import (
    "os"
    "strings"

    "github.com/google/uuid"
    "github.com/valeai/multitenant-auth-service/internal/domain"
    "github.com/valeai/multitenant-auth-service/internal/repository/interfaces"
)

type DevSeeder struct {
    UserRepo         interfaces.UserRepository
    OrganizationRepo interfaces.OrganizationRepository
    MembershipRepo   interfaces.MembershipRepository
    RoleRepo         interfaces.RoleRepository
}

func NewDevSeeder(u interfaces.UserRepository, o interfaces.OrganizationRepository, m interfaces.MembershipRepository, r interfaces.RoleRepository) *DevSeeder {
    return &DevSeeder{UserRepo: u, OrganizationRepo: o, MembershipRepo: m, RoleRepo: r}
}

func (s *DevSeeder) Run() error {
    if strings.ToLower(os.Getenv("APP_ENV")) != "development" {
        return nil
    }

    email := "dev@example.com"
    u, err := s.UserRepo.FindByEmail(email)
    if err != nil {
        return err
    }
    if u == nil {
        u = &domain.User{ID: uuid.New(), Provider: "dev", ProviderUserID: "dev-1", Name: "Dev User", Email: email}
        if err := s.UserRepo.Create(u); err != nil {
            return err
        }
    }

    slug := "dev-org"
    org, err := s.OrganizationRepo.FindBySlug(slug)
    if err != nil {
        return err
    }
    if org == nil {
        org = &domain.Organization{ID: uuid.New(), Name: "Dev Organization", Slug: slug, OwnerUserID: u.ID}
        if err := s.OrganizationRepo.Create(org); err != nil {
            return err
        }
    }

    owner := &domain.Role{ID: uuid.New(), OrganizationID: &org.ID, Name: "owner", Description: "owner"}
    if err := s.RoleRepo.Create(owner); err != nil {
        return err
    }

    mem := &domain.OrganizationMembership{ID: uuid.New(), OrganizationID: org.ID, UserID: u.ID, RoleID: owner.ID, IsActive: true}
    if err := s.MembershipRepo.Add(mem); err != nil {
        return err
    }
    return nil
}

