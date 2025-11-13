package rbac

import "errors"

var (
    ErrUnauthorized         = errors.New("unauthorized")
    ErrOrganizationRequired = errors.New("organization header missing")
    ErrForbidden            = errors.New("forbidden")
    ErrRoleRequired         = errors.New("role required")
    ErrPermissionRequired   = errors.New("permission required")
    ErrMembershipNotFound   = errors.New("user is not a member of this organization")
)

