package integration

import (
    "os"
    "testing"
    "github.com/stretchr/testify/assert"
    pgrepo "github.com/valeai/multitenant-auth-service/internal/repository/postgres/rbac"
    srvc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

func TestAdminRBACIntegration_Flow(t *testing.T) {
    if os.Getenv("INTEGRATION_TESTS") != "1" { t.Skip("skip integration; set INTEGRATION_TESTS=1") }
    db := SetupTestDB()
    RunMigrations(db)
    CleanTables(db)
    pr := pgrepo.NewPermissionRepo(db)
    rr := pgrepo.NewRoleRepo(db)
    gr := pgrepo.NewGrantRepo(db)
    org := pgrepo.NewPostgresOrgRBACRepository(db)
    ps := srvc.NewPermissionService(pr)
    rs := srvc.NewRoleService(rr)
    ac := srvc.NewAccessControlService(gr, rr, pr, org)

    p, err := ps.CreatePermission("User Read","user.read")
    assert.NoError(t, err)
    r, err := rs.CreateRole("Admin","admin")
    assert.NoError(t, err)
    assert.NoError(t, rs.AssignPermission(r.ID, p.ID))
    assert.NoError(t, ac.GrantRoleToUser(1, r.ID))
    assert.NoError(t, ac.GrantPermissionToUser(1, p.ID))
    perms, err := ac.ResolveFinalUserPermissions(1)
    assert.NoError(t, err)
    assert.NotEmpty(t, perms)
}

