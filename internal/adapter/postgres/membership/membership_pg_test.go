package membership

import (
    "testing"

    "github.com/glebarez/sqlite"
    "gorm.io/gorm"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/domain"
)

func setupSQLite() *gorm.DB {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    if err != nil {
        panic(err)
    }
    if err := db.AutoMigrate(&domain.User{}, &domain.Organization{}, &domain.Role{}, &domain.OrganizationMembership{}); err != nil {
        panic(err)
    }
    return db
}

func TestPostgresMembershipAdapter_AddAndFind(t *testing.T) {
    t.Skip("adapter test requer BD com suporte a uuid_generate_v4 (Postgres)")
    db := setupSQLite()
    adapter := NewPostgresMembershipAdapter(db)

    user := domain.User{ID: uuid.New(), Provider: "test", ProviderUserID: "u1", Email: "u1@example.com", Name: "U1"}
    org := domain.Organization{ID: uuid.New(), Name: "Org", Slug: "org", OwnerUserID: user.ID}
    role := domain.Role{ID: uuid.New(), Name: "Member", Description: "member"}
    if err := db.Create(&user).Error; err != nil { t.Fatalf("seed user failed: %v", err) }
    if err := db.Create(&org).Error; err != nil { t.Fatalf("seed org failed: %v", err) }
    if err := db.Create(&role).Error; err != nil { t.Fatalf("seed role failed: %v", err) }

    mem := &domain.OrganizationMembership{ID: uuid.New(), OrganizationID: org.ID, UserID: user.ID, RoleID: role.ID, IsActive: true}
    if err := adapter.Add(mem); err != nil {
        t.Fatalf("Add failed: %v", err)
    }

    got, err := adapter.FindByUserAndOrg(user.ID, org.ID)
    if err != nil { t.Fatalf("FindByUserAndOrg error: %v", err) }
    if got == nil { t.Fatalf("expected membership, got nil") }
    if got.UserID != user.ID || got.OrganizationID != org.ID || got.RoleID != role.ID {
        t.Fatalf("unexpected membership fields")
    }
}

func TestPostgresMembershipAdapter_ListMembers(t *testing.T) {
    t.Skip("adapter test requer BD com suporte a uuid_generate_v4 (Postgres)")
    db := setupSQLite()
    adapter := NewPostgresMembershipAdapter(db)

    user1 := domain.User{ID: uuid.New(), Provider: "test", ProviderUserID: "u1", Email: "u1@example.com", Name: "U1"}
    user2 := domain.User{ID: uuid.New(), Provider: "test", ProviderUserID: "u2", Email: "u2@example.com", Name: "U2"}
    org := domain.Organization{ID: uuid.New(), Name: "Org", Slug: "org", OwnerUserID: user1.ID}
    role := domain.Role{ID: uuid.New(), Name: "Member", Description: "member"}
    db.Create(&user1); db.Create(&user2); db.Create(&org); db.Create(&role)

    m1 := &domain.OrganizationMembership{ID: uuid.New(), OrganizationID: org.ID, UserID: user1.ID, RoleID: role.ID, IsActive: true}
    m2 := &domain.OrganizationMembership{ID: uuid.New(), OrganizationID: org.ID, UserID: user2.ID, RoleID: role.ID, IsActive: true}
    if err := adapter.Add(m1); err != nil { t.Fatalf("Add m1 failed: %v", err) }
    if err := adapter.Add(m2); err != nil { t.Fatalf("Add m2 failed: %v", err) }

    list, err := adapter.ListMembers(org.ID)
    if err != nil { t.Fatalf("ListMembers error: %v", err) }
    if len(list) != 2 { t.Fatalf("expected 2 members, got %d", len(list)) }
}
