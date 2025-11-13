package integration

import (
    "os"
    "testing"

    "github.com/google/uuid"

    orgpg "github.com/valeai/multitenant-auth-service/internal/adapter/postgres/organization"
    mempg "github.com/valeai/multitenant-auth-service/internal/adapter/postgres/membership"
    "github.com/valeai/multitenant-auth-service/internal/domain"
)

func TestOrganizationIntegration_CRUD_AndListByUser(t *testing.T) {
    if os.Getenv("INTEGRATION_TESTS") != "1" {
        t.Skip("skipping organization integration test; set INTEGRATION_TESTS=1 to run")
    }

    db := SetupTestDB()
    RunMigrations(db)

    orgRepo := orgpg.NewPostgresOrganizationAdapter(db)
    memRepo := mempg.NewPostgresMembershipAdapter(db)

    userID := uuid.New()

    // Create
    created := &domain.Organization{ID: uuid.New(), Name: "Org 1", Slug: "org-1", OwnerUserID: userID}
    if err := orgRepo.Create(created); err != nil { t.Fatalf("create failed: %v", err) }

    // Update
    created.Name = "Org 1 Updated"
    if err := orgRepo.Update(created); err != nil { t.Fatalf("update failed: %v", err) }

    // FindByID
    got, err := orgRepo.FindByID(created.ID)
    if err != nil || got == nil { t.Fatalf("find by id failed: %v", err) }
    if got.Name != "Org 1 Updated" { t.Fatalf("unexpected name: %s", got.Name) }

    // ListAll
    listAll, err := orgRepo.ListAll()
    if err != nil { t.Fatalf("list all failed: %v", err) }
    if len(listAll) == 0 { t.Fatalf("expected at least one organization") }

    // Membership and ListByUser
    mem := &domain.OrganizationMembership{ID: uuid.New(), OrganizationID: created.ID, UserID: userID, RoleID: uuid.New(), IsActive: true}
    if err := memRepo.Add(mem); err != nil { t.Fatalf("add membership failed: %v", err) }
    listMine, err := orgRepo.ListByUser(userID)
    if err != nil { t.Fatalf("list by user failed: %v", err) }
    if len(listMine) != 1 { t.Fatalf("expected 1 organization, got %d", len(listMine)) }
}
