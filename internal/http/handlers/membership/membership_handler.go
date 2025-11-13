package membership

import (
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/http/middleware/rbac"
    svc "github.com/valeai/multitenant-auth-service/internal/service/membership"
)

type MembershipHandler struct {
    membershipService svc.MembershipService
}

func NewMembershipHandler(s svc.MembershipService) *MembershipHandler {
    return &MembershipHandler{membershipService: s}
}

type InviteMemberRequest struct {
    UserID string `json:"userId" example:"3f6f6b6a-1d7d-4f9e-8b1c-1b2c3d4e5f6a"`
    RoleID string `json:"roleId" example:"00000000-0000-0000-0000-000000000000"`
}

func (h *MembershipHandler) InviteMember(c *fiber.Ctx) error {
    // InviteMember godoc
    // @Summary      Invite member to organization
    // @Tags         Memberships
    // @Accept       json
    // @Produce      json
    // @Param        request body inviteMemberRequest true "Invite Data"
    // @Success      200 {object} map[string]interface{}
    // @Failure      400 {object} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Router       /memberships [post]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.OrganizationID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "organization not loaded")
    }

    var req InviteMemberRequest
    if err := c.BodyParser(&req); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
    }
    if req.UserID == "" {
        return fiber.NewError(fiber.StatusBadRequest, "userId is required")
    }

    orgUUID, err := uuid.Parse(authCtx.OrganizationID)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid organization id")
    }
    userUUID, err := uuid.Parse(req.UserID)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid user id")
    }
    var roleUUID uuid.UUID
    if req.RoleID != "" {
        roleUUID, err = uuid.Parse(req.RoleID)
        if err != nil {
            return fiber.NewError(fiber.StatusBadRequest, "invalid role id")
        }
    }

    if err := h.membershipService.AddUserToOrganization(userUUID, orgUUID, roleUUID); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }

    m, err := h.membershipService.GetMembership(userUUID, orgUUID)
    if err != nil || m == nil {
        return fiber.NewError(fiber.StatusBadRequest, "failed to fetch membership")
    }

    return c.JSON(fiber.Map{
        "id":            m.ID,
        "organizationId": m.OrganizationID,
        "userId":        m.UserID,
        "roleId":        m.RoleID,
        "createdAt":     m.CreatedAt,
    })
}

func (h *MembershipHandler) ListMembers(c *fiber.Ctx) error {
    // ListMembers godoc
    // @Summary      List organization members
    // @Tags         Memberships
    // @Produce      json
    // @Success      200 {array} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Router       /memberships [get]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.OrganizationID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "organization not loaded")
    }

    orgUUID, err := uuid.Parse(authCtx.OrganizationID)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid organization id")
    }

    members, err := h.membershipService.ListMembers(orgUUID)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }

    list := []fiber.Map{}
    for _, m := range members {
        list = append(list, fiber.Map{
            "id":            m.ID,
            "organizationId": m.OrganizationID,
            "userId":        m.UserID,
            "roleId":        m.RoleID,
            "createdAt":     m.CreatedAt,
        })
    }
    return c.JSON(list)
}
