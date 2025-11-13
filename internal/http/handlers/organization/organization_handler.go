package organization

import (
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"

    "github.com/valeai/multitenant-auth-service/internal/http/middleware/rbac"
    svc "github.com/valeai/multitenant-auth-service/internal/service/organization"
)

type OrganizationHandler struct {
    orgService svc.OrganizationService
}

func NewOrganizationHandler(s svc.OrganizationService) *OrganizationHandler {
    return &OrganizationHandler{orgService: s}
}

type CreateOrganizationRequest struct {
    Name string `json:"name" example:"Minha Empresa"`
}

func (h *OrganizationHandler) CreateOrganization(c *fiber.Ctx) error {
    // CreateOrganization godoc
    // @Summary      Create a new organization
    // @Description  Creates a new tenant for the authenticated user
    // @Tags         Organizations
    // @Accept       json
    // @Produce      json
    // @Param        request body createOrganizationRequest true "Organization Data"
    // @Success      200 {object} map[string]interface{}
    // @Failure      400 {object} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Router       /organizations [post]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.UserID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
    }

    var req CreateOrganizationRequest
    if err := c.BodyParser(&req); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
    }
    if req.Name == "" {
        return fiber.NewError(fiber.StatusBadRequest, "name is required")
    }

    ownerID, err := uuid.Parse(authCtx.UserID)
    if err != nil {
        return fiber.NewError(fiber.StatusUnauthorized, "invalid user id")
    }

    org, err := h.orgService.CreateOrganization(ownerID, req.Name)
    if err != nil || org == nil {
        return fiber.NewError(fiber.StatusBadRequest, "failed to create organization")
    }

    return c.JSON(fiber.Map{
        "id":        org.ID,
        "name":      org.Name,
        "slug":      org.Slug,
        "createdAt": org.CreatedAt,
    })
}

type UpdateOrganizationRequest struct {
    Name string `json:"name" example:"Novo Nome da Empresa"`
}

func (h *OrganizationHandler) UpdateOrganization(c *fiber.Ctx) error {
    // UpdateOrganization godoc
    // @Summary      Update organization
    // @Tags         Organizations
    // @Accept       json
    // @Produce      json
    // @Param        id   path      string true  "Organization ID"
    // @Param        request body updateOrganizationRequest true "Update Data"
    // @Success      200 {object} map[string]interface{}
    // @Failure      400 {object} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Router       /organizations/{id} [put]
    idParam := c.Params("id")
    oid, err := uuid.Parse(idParam)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid organization id")
    }
    var req UpdateOrganizationRequest
    if err := c.BodyParser(&req); err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid request body")
    }
    org, err := h.orgService.UpdateOrganization(oid, req.Name)
    if err != nil || org == nil {
        return fiber.NewError(fiber.StatusBadRequest, "failed to update organization")
    }
    return c.JSON(fiber.Map{
        "id":        org.ID,
        "name":      org.Name,
        "slug":      org.Slug,
        "createdAt": org.CreatedAt,
    })
}

func (h *OrganizationHandler) GetOrganizationByID(c *fiber.Ctx) error {
    // GetOrganizationByID godoc
    // @Summary      Get organization by ID
    // @Tags         Organizations
    // @Produce      json
    // @Param        id   path      string true  "Organization ID"
    // @Success      200 {object} map[string]interface{}
    // @Failure      400 {object} map[string]interface{}
    // @Failure      401 {object} map[string]interface{}
    // @Failure      404 {object} map[string]interface{}
    // @Router       /organizations/{id} [get]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.OrganizationID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "organization not loaded")
    }

    idParam := c.Params("id")
    if idParam == "" {
        return fiber.NewError(fiber.StatusBadRequest, "missing organization id")
    }
    oid, err := uuid.Parse(idParam)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, "invalid organization id")
    }

    org, err := h.orgService.GetOrganizationByID(oid)
    if err != nil || org == nil {
        return fiber.NewError(fiber.StatusNotFound, "organization not found")
    }

    return c.JSON(fiber.Map{
        "id":        org.ID,
        "name":      org.Name,
        "slug":      org.Slug,
        "createdAt": org.CreatedAt,
    })
}

func (h *OrganizationHandler) ListAllOrganizations(c *fiber.Ctx) error {
    // ListAllOrganizations godoc
    // @Summary      List all organizations
    // @Tags         Organizations
    // @Produce      json
    // @Success      200 {array} map[string]interface{}
    // @Router       /organizations [get]
    orgs, err := h.orgService.ListAllOrganizations()
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }
    list := []fiber.Map{}
    for _, org := range orgs {
        list = append(list, fiber.Map{
            "id":        org.ID,
            "name":      org.Name,
            "slug":      org.Slug,
            "createdAt": org.CreatedAt,
        })
    }
    return c.JSON(list)
}

func (h *OrganizationHandler) ListUserOrganizations(c *fiber.Ctx) error {
    // ListUserOrganizations godoc
    // @Summary      List organizations of the authenticated user
    // @Tags         Organizations
    // @Produce      json
    // @Success      200 {array} map[string]interface{}
    // @Router       /organizations/mine [get]
    authCtx, ok := rbac.GetAuthContext(c)
    if !ok || authCtx.UserID == "" {
        return fiber.NewError(fiber.StatusUnauthorized, "authentication required")
    }
    userID, err := uuid.Parse(authCtx.UserID)
    if err != nil {
        return fiber.NewError(fiber.StatusUnauthorized, "invalid user id")
    }
    orgs, err := h.orgService.ListOrganizationsByUser(userID)
    if err != nil {
        return fiber.NewError(fiber.StatusBadRequest, err.Error())
    }
    list := []fiber.Map{}
    for _, org := range orgs {
        list = append(list, fiber.Map{
            "id":        org.ID,
            "name":      org.Name,
            "slug":      org.Slug,
            "createdAt": org.CreatedAt,
        })
    }
    return c.JSON(list)
}
