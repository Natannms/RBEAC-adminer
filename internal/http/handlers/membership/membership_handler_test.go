package membership

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "strings"
    "testing"

    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/domain"
    rbac "github.com/valeai/multitenant-auth-service/internal/http/middleware/rbac"
)

type mockMembershipService struct {
    addedUserID uuid.UUID
    addedOrgID  uuid.UUID
    addedRoleID uuid.UUID
    membership  *domain.OrganizationMembership
    list        []domain.OrganizationMembership
    addErr      error
}

func (m *mockMembershipService) AddUserToOrganization(userID, orgID, roleID uuid.UUID) error {
    m.addedUserID = userID
    m.addedOrgID = orgID
    m.addedRoleID = roleID
    return m.addErr
}

func (m *mockMembershipService) GetMembership(userID, orgID uuid.UUID) (*domain.OrganizationMembership, error) {
    return m.membership, nil
}

func (m *mockMembershipService) ListMembers(orgID uuid.UUID) ([]domain.OrganizationMembership, error) {
    return m.list, nil
}

func TestInviteMember_Success(t *testing.T) {
    svc := &mockMembershipService{}
    h := NewMembershipHandler(svc)

    app := fiber.New()
    app.Post("/memberships", func(c *fiber.Ctx) error {
        rbac.SetAuthContext(c, &rbac.AuthContext{UserID: uuid.NewString(), OrganizationID: uuid.NewString()})
        return h.InviteMember(c)
    })

    userID := uuid.New()
    roleID := uuid.New()
    body := `{"userId":"` + userID.String() + `","roleId":"` + roleID.String() + `"}`
    req := httptest.NewRequest(http.MethodPost, "/memberships", strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")

    svc.membership = &domain.OrganizationMembership{ID: uuid.New(), OrganizationID: uuid.New(), UserID: userID, RoleID: roleID}

    resp, err := app.Test(req)
    if err != nil {
        t.Fatalf("error executing request: %v", err)
    }
    if resp.StatusCode != http.StatusOK {
        t.Fatalf("expected status 200, got %d", resp.StatusCode)
    }

    var out map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
        t.Fatalf("invalid json: %v", err)
    }
    if out["userId"].(string) != userID.String() {
        t.Fatalf("expected userId %s, got %v", userID.String(), out["userId"])
    }
    if out["roleId"].(string) != roleID.String() {
        t.Fatalf("expected roleId %s, got %v", roleID.String(), out["roleId"])
    }
}

func TestListMembers_Success(t *testing.T) {
    svc := &mockMembershipService{}
    h := NewMembershipHandler(svc)

    app := fiber.New()
    app.Get("/memberships", func(c *fiber.Ctx) error {
        rbac.SetAuthContext(c, &rbac.AuthContext{UserID: uuid.NewString(), OrganizationID: uuid.NewString()})
        return h.ListMembers(c)
    })

    u1 := uuid.New()
    u2 := uuid.New()
    r1 := uuid.New()
    r2 := uuid.New()
    svc.list = []domain.OrganizationMembership{
        {ID: uuid.New(), OrganizationID: uuid.New(), UserID: u1, RoleID: r1},
        {ID: uuid.New(), OrganizationID: uuid.New(), UserID: u2, RoleID: r2},
    }

    req := httptest.NewRequest(http.MethodGet, "/memberships", nil)
    resp, err := app.Test(req)
    if err != nil {
        t.Fatalf("error executing request: %v", err)
    }
    if resp.StatusCode != http.StatusOK {
        t.Fatalf("expected status 200, got %d", resp.StatusCode)
    }

    var out []map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
        t.Fatalf("invalid json: %v", err)
    }
    if len(out) != 2 {
        t.Fatalf("expected 2 members, got %d", len(out))
    }
}

