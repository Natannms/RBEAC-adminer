package rbac

import (
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"
    "github.com/gofiber/fiber/v2"
    h "github.com/valeai/multitenant-auth-service/internal/http/handlers"
    "github.com/valeai/multitenant-auth-service/internal/models"
    pgrepo "github.com/valeai/multitenant-auth-service/internal/repository/rbac"
    svc "github.com/valeai/multitenant-auth-service/internal/services/rbac"
)

type mockRoleRepo struct{ byKey *models.Role }
func (m *mockRoleRepo) Create(name, key string) (*models.Role, error) { return &models.Role{ID: 1, Name: name, Key: key}, nil }
func (m *mockRoleRepo) List() ([]models.Role, error) { return []models.Role{{ID: 1, Name: "Admin", Key: "admin"}}, nil }
func (m *mockRoleRepo) AssignPermission(roleID, permID uint) error { return nil }
func (m *mockRoleRepo) GetPermissions(roleID uint) ([]models.Permission, error) { return nil, nil }
func (m *mockRoleRepo) GetByKey(key string) (*models.Role, error) { return &models.Role{ID: 1, Name: "Admin", Key: key}, nil }

type mockPermRepo struct{}
func (m *mockPermRepo) Create(name, key string) (*models.Permission, error) { return &models.Permission{ID: 1, Name: name, Key: key}, nil }
func (m *mockPermRepo) List() ([]models.Permission, error) { return []models.Permission{{ID: 1, Name: "User Read", Key: "user.read"}}, nil }
func (m *mockPermRepo) GetByKey(key string) (*models.Permission, error) { return &models.Permission{ID: 1, Name: "User Read", Key: key}, nil }

type mockGrantRepo struct{}
func (m *mockGrantRepo) GrantRoleToUser(userID, roleID uint) error { return nil }
func (m *mockGrantRepo) RevokeRoleFromUser(userID, roleID uint) error { return nil }
func (m *mockGrantRepo) GrantPermissionToUser(userID, permID uint) error { return nil }
func (m *mockGrantRepo) RevokePermissionFromUser(userID, permID uint) error { return nil }
func (m *mockGrantRepo) GetUserRoles(userID uint) ([]models.Role, error) { return nil, nil }
func (m *mockGrantRepo) GetUserPermissions(userID uint) ([]models.Permission, error) { return nil, nil }

type mockOrgRepo struct{}
func (m *mockOrgRepo) GrantRoleToUser(orgID, userID, roleID uint) error { return nil }
func (m *mockOrgRepo) RevokeRoleFromUser(orgID, userID, roleID uint) error { return nil }
func (m *mockOrgRepo) GetUserRolesInOrg(orgID, userID uint) ([]models.Role, error) { return nil, nil }
func (m *mockOrgRepo) GrantPermissionToUser(orgID, userID, permID uint) error { return nil }
func (m *mockOrgRepo) RevokePermissionFromUser(orgID, userID, permID uint) error { return nil }
func (m *mockOrgRepo) GetUserPermissionsInOrg(orgID, userID uint) ([]models.Permission, error) { return nil, nil }

var _ pgrepo.RoleRepository = (*mockRoleRepo)(nil)
var _ pgrepo.PermissionRepository = (*mockPermRepo)(nil)
var _ pgrepo.GrantRepository = (*mockGrantRepo)(nil)
var _ pgrepo.OrgRBACRepository = (*mockOrgRepo)(nil)

func buildHandler() *h.AdminRBACHandler {
    rr := &mockRoleRepo{}
    pr := &mockPermRepo{}
    gr := &mockGrantRepo{}
    or := &mockOrgRepo{}
    rs := svc.NewRoleService(rr)
    ps := svc.NewPermissionService(pr)
    ac := svc.NewAccessControlService(gr, rr, pr, or)
    return h.NewAdminRBACHandler(rs, ps, ac)
}

func TestAdminRBACHandler_CreatePermission(t *testing.T) {
    handler := buildHandler()
    app := fiber.New()
    app.Post("/admin/rbac/permissions", handler.CreatePermission)
    req := httptest.NewRequest(http.MethodPost, "/admin/rbac/permissions", strings.NewReader(`{"name":"User Read","key":"user.read"}`))
    req.Header.Set("Content-Type", "application/json")
    resp, err := app.Test(req)
    if err != nil { t.Fatalf("request error: %v", err) }
    if resp.StatusCode != 200 { t.Fatalf("expected 200, got %d", resp.StatusCode) }
}

func TestAdminRBACHandler_CreateRole(t *testing.T) {
    handler := buildHandler()
    app := fiber.New()
    app.Post("/admin/rbac/roles", handler.CreateRole)
    req := httptest.NewRequest(http.MethodPost, "/admin/rbac/roles", strings.NewReader(`{"name":"Admin","key":"admin"}`))
    req.Header.Set("Content-Type", "application/json")
    resp, err := app.Test(req)
    if err != nil { t.Fatalf("request error: %v", err) }
    if resp.StatusCode != 200 { t.Fatalf("expected 200, got %d", resp.StatusCode) }
}

func TestAdminRBACHandler_AssignPermissionToRole(t *testing.T) {
    handler := buildHandler()
    app := fiber.New()
    app.Post("/admin/rbac/roles/:roleKey/assign/:permKey", handler.AssignPermissionToRole)
    req := httptest.NewRequest(http.MethodPost, "/admin/rbac/roles/admin/assign/user.read", nil)
    resp, err := app.Test(req)
    if err != nil { t.Fatalf("request error: %v", err) }
    if resp.StatusCode != 200 { t.Fatalf("expected 200, got %d", resp.StatusCode) }
}

func TestAdminRBACHandler_GrantRoleToUser(t *testing.T) {
    handler := buildHandler()
    app := fiber.New()
    app.Post("/admin/rbac/user/:userID/role/:roleKey/grant", handler.GrantRoleToUser)
    req := httptest.NewRequest(http.MethodPost, "/admin/rbac/user/1/role/admin/grant", nil)
    resp, err := app.Test(req)
    if err != nil { t.Fatalf("request error: %v", err) }
    if resp.StatusCode != 200 { t.Fatalf("expected 200, got %d", resp.StatusCode) }
}

func TestAdminRBACHandler_OrgGrants(t *testing.T) {
    handler := buildHandler()
    app := fiber.New()
    app.Post("/admin/rbac/org/:orgID/user/:userID/role/:roleKey/grant", handler.GrantRoleToUserOrg)
    app.Post("/admin/rbac/org/:orgID/user/:userID/permission/:permKey/grant", handler.GrantPermissionToUserOrg)
    req1 := httptest.NewRequest(http.MethodPost, "/admin/rbac/org/1/user/1/role/admin/grant", nil)
    resp1, err := app.Test(req1)
    if err != nil { t.Fatalf("request error: %v", err) }
    if resp1.StatusCode != 200 { t.Fatalf("expected 200, got %d", resp1.StatusCode) }
    req2 := httptest.NewRequest(http.MethodPost, "/admin/rbac/org/1/user/1/permission/user.read/grant", nil)
    resp2, err := app.Test(req2)
    if err != nil { t.Fatalf("request error: %v", err) }
    if resp2.StatusCode != 200 { t.Fatalf("expected 200, got %d", resp2.StatusCode) }
}
