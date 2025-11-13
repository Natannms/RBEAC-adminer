package integration

import (
    "testing"
    "time"
    "github.com/stretchr/testify/assert"
    "github.com/valeai/multitenant-auth-service/internal/auth"
    pgrepo "github.com/valeai/multitenant-auth-service/internal/repository/postgres/rbac"
    rrepo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
    srvc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

func buildRBAC(t *testing.T) (*srvc.PermissionService, *srvc.RoleService, *srvc.AccessControlService, rrepo.PermissionRepository, rrepo.RoleRepository) {
    requireIntegration(t)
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
    _ = auth.NewJWTManager("secret", time.Minute) // ensure jwt dependency present
    return ps, rs, ac, pr, rr
}

func TestRBACIntegration_Flow(t *testing.T){
    ps, rs, ac, pr, rr := buildRBAC(t)
    p, err := ps.CreatePermission("User Create","user.create")
    assert.NoError(t, err)
    r, err := rs.CreateRole("Admin","admin")
    assert.NoError(t, err)
    err = rs.AssignPermission(r.ID, p.ID)
    assert.NoError(t, err)
    err = ac.GrantRoleToUser(1, r.ID)
    assert.NoError(t, err)
    perms, err := ac.ResolveFinalUserPermissions(1)
    assert.NoError(t, err)
    assert.GreaterOrEqual(t, len(perms), 1)
    _ = pr; _ = rr
}
