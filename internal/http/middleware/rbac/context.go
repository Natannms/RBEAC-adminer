package rbac

type AuthContext struct {
    UserID         string
    OrganizationID string
    Roles          []string
    Permissions    []string
}

const ContextKey = "auth_ctx"

