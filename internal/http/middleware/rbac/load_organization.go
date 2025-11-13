package rbac

import (
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/valeai/multitenant-auth-service/internal/service/membership"
	"github.com/valeai/multitenant-auth-service/internal/service/organization"
	"github.com/valeai/multitenant-auth-service/internal/service/permission"
	"github.com/valeai/multitenant-auth-service/internal/service/role"
)

type LoadOrganizationMiddleware struct {
	OrgService        organization.OrganizationService
	MembershipService membership.MembershipService
	RoleService       role.RoleService
	PermissionService permission.PermissionService
}

func NewLoadOrganizationMiddleware(
	org organization.OrganizationService,
	ms membership.MembershipService,
	rs role.RoleService,
	ps permission.PermissionService,
) *LoadOrganizationMiddleware {
	return &LoadOrganizationMiddleware{
		OrgService:        org,
		MembershipService: ms,
		RoleService:       rs,
		PermissionService: ps,
	}
}

func (m *LoadOrganizationMiddleware) LoadCurrentOrganization() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authCtx, ok := GetAuthContext(c)
		if !ok || authCtx.UserID == "" {
			return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
		}

		orgIDStr := ExtractOrgIDFromHeader(c)
		if orgIDStr == "" {
			return fiber.NewError(fiber.StatusBadRequest, "X-Organization-ID header required")
		}

		orgID, err := uuid.Parse(orgIDStr)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "invalid organization id")
		}

		if _, err := m.OrgService.GetOrganizationByID(orgID); err != nil {
			return fiber.NewError(fiber.StatusNotFound, "organization not found")
		}

		userUUID, err := uuid.Parse(authCtx.UserID)
		if err != nil {
			return fiber.NewError(fiber.StatusUnauthorized, "invalid user id format")
		}

		membershipRec, err := m.MembershipService.GetMembership(userUUID, orgID)
		if err != nil || membershipRec == nil {
			orgRec, _ := m.OrgService.GetOrganizationByID(orgID)
			if orgRec != nil && orgRec.OwnerUserID == userUUID {
				roles, _ := m.RoleService.ListRolesByOrganization(orgID)
				var ownerRoleID uuid.UUID
				for _, r := range roles {
					if strings.EqualFold(r.Name, "owner") {
						ownerRoleID = r.ID
						break
					}
				}
				if ownerRoleID == uuid.Nil {
					ownerRole, _ := m.RoleService.CreateRole("owner", "organization owner", &orgID)
					if ownerRole != nil {
						ownerRoleID = ownerRole.ID
					}
				}
				if ownerRoleID != uuid.Nil {
					_ = m.MembershipService.AddUserToOrganization(userUUID, orgID, ownerRoleID)
					membershipRec, _ = m.MembershipService.GetMembership(userUUID, orgID)
				}
			}
			if membershipRec == nil {
				return fiber.NewError(fiber.StatusForbidden, "user is not a member of this organization")
			}
		}

		var rolesList []string
		if membershipRec.Role.Name != "" {
			rolesList = []string{membershipRec.Role.Name}
		} else {
			rolesList = []string{}
		}

		permsList := []string{}

		authCtx.OrganizationID = orgIDStr
		authCtx.Roles = rolesList
		authCtx.Permissions = permsList
		SetAuthContext(c, authCtx)

		return c.Next()
	}
}
