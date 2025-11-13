package seeds

import (
    "github.com/valeai/multitenant-auth-service/internal/models"
    repo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
)

type RBACSeeder struct {
    perms repo.PermissionRepository
    roles repo.RoleRepository
}

func NewRBACSeeder(p repo.PermissionRepository, r repo.RoleRepository) *RBACSeeder { return &RBACSeeder{perms: p, roles: r} }

func (s *RBACSeeder) Run() error {
    permKeys := []struct{ name, key string }{
        {"Tenant Create", "tenant.create"},
        {"Tenant Update", "tenant.update"},
        {"Tenant Delete", "tenant.delete"},
        {"User Create", "user.create"},
        {"User Update", "user.update"},
        {"User Delete", "user.delete"},
        {"Membership Add", "membership.add"},
        {"Membership Remove", "membership.remove"},
        {"RBAC Role Assign", "rbac.role.assign"},
        {"RBAC Permission Assign", "rbac.permission.assign"},
        {"RBAC View", "rbac.view"},
    }
    var permMap = map[string]*models.Permission{}
    for _, pk := range permKeys {
        p, err := s.perms.Create(pk.name, pk.key)
        if err != nil { return err }
        permMap[pk.key] = p
    }
    roleKeys := []struct{ name, key string }{
        {"Owner", "owner"}, {"Admin", "admin"}, {"Manager", "manager"}, {"Member", "member"}, {"Viewer", "viewer"},
    }
    var roles = map[string]*models.Role{}
    for _, rk := range roleKeys {
        r, err := s.roles.Create(rk.name, rk.key)
        if err != nil { return err }
        roles[rk.key] = r
    }
    // owner gets all
    for _, p := range permMap { _ = s.roles.AssignPermission(roles["owner"].ID, p.ID) }
    // admin basic
    base := []string{"tenant.update", "user.create", "user.update", "membership.add", "rbac.view"}
    for _, k := range base { _ = s.roles.AssignPermission(roles["admin"].ID, permMap[k].ID) }
    return nil
}

